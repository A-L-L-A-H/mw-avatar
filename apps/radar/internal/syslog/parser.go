// Package syslog parses authorized syslog events into minimized metadata records.
// It never interprets message content as payload or user behavior.
package syslog

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const maxMessageLength = 512

// Event is a minimized syslog event ready for persistence.
type Event struct {
	Facility  int
	Severity  int
	Timestamp time.Time
	Hostname  string
	AppName   string
	Message   string
}

// ParseMessage parses RFC 3164 or RFC 5424 syslog lines. Raw messages are bounded and
// simple credential-looking tokens are redacted before storage.
func ParseMessage(line string, receivedAt time.Time) (Event, error) {
	line = strings.TrimRight(line, "\r\n")
	if len(line) < 4 || line[0] != '<' {
		return Event{}, fmt.Errorf("syslog: missing priority")
	}
	end := strings.IndexByte(line, '>')
	if end < 1 {
		return Event{}, fmt.Errorf("syslog: malformed priority")
	}
	pri, err := strconv.Atoi(line[1:end])
	if err != nil || pri < 0 || pri > 191 {
		return Event{}, fmt.Errorf("syslog: invalid priority %q", line[1:end])
	}
	body := strings.TrimSpace(line[end+1:])
	event := Event{
		Facility:  pri / 8,
		Severity:  pri % 8,
		Timestamp: receivedAt.UTC(),
	}
	if body == "" {
		return event, nil
	}

	// RFC 5424: VERSION SP TIMESTAMP SP HOSTNAME SP APP-NAME SP PROCID SP MSGID SP STRUCTURED-DATA [SP MSG]
	if body[0] >= '0' && body[0] <= '9' {
		parts := strings.SplitN(body, " ", 7)
		if len(parts) >= 6 {
			version, err := strconv.Atoi(parts[0])
			if err != nil || version < 1 {
				return Event{}, fmt.Errorf("syslog: invalid RFC 5424 version %q", parts[0])
			}
			if parsed, err := time.Parse(time.RFC3339Nano, parts[1]); err == nil {
				event.Timestamp = parsed.UTC()
			}
			event.Hostname = bound(parts[2], 128)
			event.AppName = bound(parts[3], 128)
			msg := ""
			if len(parts) >= 7 {
				msg = strings.TrimSpace(parts[6])
			}
			event.Message = minimize(msg)
			return event, nil
		}
	}

	// RFC 3164: Mmm dd hh:mm:ss HOSTNAME TAG: MESSAGE
	fields := strings.Fields(body)
	if len(fields) >= 3 {
		stamp := strings.Join(fields[:3], " ")
		for _, layout := range []string{"Jan _2 15:04:05", "Jan  2 15:04:05"} {
			if parsed, err := time.ParseInLocation(layout, stamp, time.UTC); err == nil {
				// BSD syslog has no year; use the receive year, never claim an observed year.
				parsed = parsed.AddDate(receivedAt.Year(), 0, 0)
				event.Timestamp = parsed.UTC()
				fields = fields[3:]
				break
			}
		}
	}
	// RFC 3164 order is HOSTNAME TAG: MESSAGE, with the hostname optional in practice.
	if len(fields) > 1 {
		event.Hostname = bound(fields[0], 128)
		fields = fields[1:]
	}
	if len(fields) > 0 {
		candidate := strings.TrimSuffix(fields[0], ":")
		// A tag is short and has no spaces; otherwise treat the first token as message text.
		if len(candidate) <= 64 && candidate != "" && candidate != fields[0] {
			event.AppName = bound(candidate, 64)
			fields = fields[1:]
		}
	}
	event.Message = minimize(strings.Join(fields, " "))
	return event, nil
}

func bound(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}

func minimize(msg string) string {
	// Redact common credential assignments in the raw event text. This is a best-effort
	// minimization step, not a guarantee that arbitrary free-form logs contain no secrets.
	lower := strings.ToLower(msg)
	for _, key := range []string{"password=", "passwd=", "secret=", "token="} {
		for searchFrom := 0; ; {
			idx := strings.Index(lower[searchFrom:], key)
			if idx < 0 {
				break
			}
			idx += searchFrom
			start := idx + len(key)
			end := start
			for end < len(msg) && msg[end] != ' ' && msg[end] != '\t' && msg[end] != ',' && msg[end] != ';' {
				end++
			}
			if end == start {
				searchFrom = start
				continue
			}
			msg = msg[:start] + "[REDACTED]" + msg[end:]
			lower = strings.ToLower(msg)
			searchFrom = start + len("[REDACTED]")
		}
	}
	if len(msg) > maxMessageLength {
		msg = msg[:maxMessageLength]
	}
	return strings.TrimSpace(msg)
}
