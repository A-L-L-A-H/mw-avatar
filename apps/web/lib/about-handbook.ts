import type { Locale } from './i18n'

export type HandbookChapterId =
  | 'story'
  | 'ecosystem'
  | 'user-onboarding'
  | 'admin-onboarding'
  | 'asset-pack'

export type AssetCategory = 'all' | 'logos' | 'editorial' | 'apps' | 'social'
export type AssetProduct = 'all' | 'avatar' | 'radar' | 'e-isp' | 'calo'
export type PreviewSurface = 'paper' | 'ink' | 'alpha'

export interface HandbookChapterNav {
  id: HandbookChapterId
  index: string
  labelId: string
  labelEn: string
}

export interface EcosystemCard {
  id: string
  index: string
  kind: 'service' | 'local-tool' | 'public-moe' | 'operations'
  kindLabelId: string
  kindLabelEn: string
  name: string
  taglineId: string
  taglineEn: string
  summaryId: string
  summaryEn: string
  runtimeId: string
  runtimeEn: string
  route: string
  ctaId: string
  ctaEn: string
  artSrc?: string
  artAltId?: string
  artAltEn?: string
}

export interface CaloMoeProfile {
  alias: string
  lane: string
  specialtyId: string
  specialtyEn: string
  bestForId: string
  bestForEn: string
}

export interface OnboardingStepItem {
  id: string
  stepNumber: string
  titleId: string
  titleEn: string
  narrativeId: string
  narrativeEn: string
  technicalPointsId: readonly string[]
  technicalPointsEn: readonly string[]
  actionHref?: string
  actionLabelId?: string
  actionLabelEn?: string
  snippet?: string
  snippetLabelId?: string
  snippetLabelEn?: string
}

export interface BrandColorToken {
  id: string
  name: string
  hex: string
  cssVar: string
  roleId: string
  roleEn: string
  swatchBg: string
  swatchFg: string
}

export interface BrandAssetItem {
  id: string
  accession: string
  category: Exclude<AssetCategory, 'all'>
  product: Exclude<AssetProduct, 'all'>
  titleId: string
  titleEn: string
  captionId: string
  captionEn: string
  usageId: string
  usageEn: string
  dimensions: string
  width: number
  height: number
  aspectClass: 'is-square' | 'is-wide' | 'is-4-3' | 'is-lockup'
  defaultSurface: PreviewSurface
  src: string
  filename: string
  format: 'PNG-32 (Alpha)' | 'PNG-24 (Archival)'
}

export const HANDBOOK_CHAPTERS: readonly HandbookChapterNav[] = [
  { id: 'story', index: '01', labelId: 'Cerita & DNA', labelEn: 'Story & DNA' },
  { id: 'ecosystem', index: '02', labelId: 'Isi Ekosistem', labelEn: 'Ecosystem' },
  { id: 'user-onboarding', index: '03', labelId: 'Onboarding User', labelEn: 'User Onboarding' },
  { id: 'admin-onboarding', index: '04', labelId: 'Onboarding Admin', labelEn: 'Admin Onboarding' },
  { id: 'asset-pack', index: '05', labelId: 'Brand & Aset PNG', labelEn: 'Brand & PNG Pack' },
] as const

export const AVATAR_RED_LINES = {
  id: [
    {
      index: '01',
      title: 'Tangan Bersih, Nol Tukang Intip',
      body: 'Alat jaringan kami membaca metadata router yang memang terbuka (DNS, lease, trafik perangkat). Kami haram membongkar HTTPS atau membaca chat pribadi siapa pun.',
    },
    {
      index: '02',
      title: 'Rumah Sendiri untuk Alat Lapangan',
      body: 'RADAR dan E-ISP sengaja dirancang jalan di perangkat lo sendiri (laptop, mini PC, atau STB) tanpa memaksa sewa cloud mahal atau menyandera data pelanggan.',
    },
    {
      index: '03',
      title: 'Jujur Soal Arsitektur AI Publik',
      body: 'Untuk AI publik (CALO), kami tidak menjual aplikasi lokal palsu. CALO adalah layanan model AI publik berbasis Mixture-of-Experts (MoE) yang tiap aliasnya sudah disetel ke jalur spesialisnya.',
    },
    {
      index: '04',
      title: 'Anti Teater 80 Slide',
      body: 'Gaya boleh santai dan agak tengil, tapi urusan waktu, uang, dan kepercayaan orang kami jaga ketat. Yang dijanjikan di awal, itu yang beneran dikirim.',
    },
  ],
  en: [
    {
      index: '01',
      title: 'Clean Hands, Zero Snooping',
      body: 'Our network tools read open router metadata only (DNS, DHCP leases, device traffic). We never crack HTTPS or peek into private messages.',
    },
    {
      index: '02',
      title: 'Own Your Field Gear',
      body: 'RADAR and E-ISP run locally on hardware you already own (laptop, mini PC, or local box) without forcing pricey cloud lock-in or holding customer records hostage.',
    },
    {
      index: '03',
      title: 'Honest Public MoE AI Architecture',
      body: 'For public AI (CALO), we do not distribute a local app. CALO is a hosted public Mixture-of-Experts (MoE) model gateway where every persona is tuned and routed to its specialist lane.',
    },
    {
      index: '04',
      title: 'No 80-Slide Theater',
      body: 'The voice stays casual and a little rogue, while trust, deadlines, and engineering rigor remain non-negotiable. What we scope is what ships.',
    },
  ],
} as const

export const ECOSYSTEM_CARDS: readonly EcosystemCard[] = [
  {
    id: 'radar',
    index: 'FILE 001',
    kind: 'local-tool',
    kindLabelId: 'ALAT LOKAL · JALAN DI PERANGKAT LO',
    kindLabelEn: 'LOCAL-FIRST TOOL · RUNS ON YOUR GEAR',
    name: 'RADAR',
    taglineId: 'Analitik aktivitas jaringan & sinyal domain khusus ekosistem MikroTik.',
    taglineEn: 'MikroTik-first network activity and open domain metadata analytics.',
    summaryId:
      'Membaca siapa yang aktif, siapa penyedot bandwidth, pola jam sibuk, dan kategori domain langsung dari router lokal. Tersedia meja uji interaktif langsung di web sebelum dipakai di lapangan.',
    summaryEn:
      'Reveals active devices, top bandwidth consumers, hourly traffic rhythm, and clean domain categories right beside your router. Includes a live interactive web workbench.',
    runtimeId: 'Local Desktop / Self-Hosted Box · Offline-First',
    runtimeEn: 'Local Desktop / Self-Hosted Box · Offline-First',
    route: 'products/radar',
    ctaId: 'Buka Meja RADAR',
    ctaEn: 'Open RADAR Workbench',
    artSrc: '/brand/pack/art-radar-sonar-4x3.png',
    artAltId: 'Ilustrasi risograph RADAR analitik jaringan',
    artAltEn: 'RADAR network analytics risograph illustration',
  },
  {
    id: 'e-isp',
    index: 'FILE 002',
    kind: 'local-tool',
    kindLabelId: 'ALAT LOKAL · DUDUK DI ATAS RADAR',
    kindLabelEn: 'LOCAL-FIRST TOOL · RIDES ON RADAR',
    name: 'E-ISP',
    taglineId: 'Billing ISP & RT/RW Net portabel tanpa drama VPS wajib.',
    taglineEn: 'Portable ISP and community broadband billing without mandatory VPS bloat.',
    summaryId:
      'Tarik daftar akun PPPoE/Hotspot langsung lewat mata RADAR, terbitkan tagihan QRIS EMVCo, kirim struk WhatsApp yang sopan, dan eksekusi isolir atau auto-buka jalur kapan saja — plus ekspor skrip RouterOS .rsc.',
    summaryEn:
      'Pulls PPPoE and Hotspot accounts directly through RADAR, generates EMVCo QRIS bills, drafts polite WhatsApp receipts, and executes isolate or auto-restore commands anytime with RouterOS .rsc export.',
    runtimeId: 'Portable Laptop / Mini PC / STB · Membutuhkan RADAR',
    runtimeEn: 'Portable Laptop / Mini PC / STB · Requires RADAR',
    route: 'products/e-isp',
    ctaId: 'Buka Simulator E-ISP',
    ctaEn: 'Open E-ISP Simulator',
    artSrc: '/brand/pack/art-eisp-billing-4x3.png',
    artAltId: 'Ilustrasi risograph E-ISP billing ISP portabel',
    artAltEn: 'E-ISP portable ISP billing risograph illustration',
  },
  {
    id: 'calo',
    index: 'FILE 003',
    kind: 'public-moe',
    kindLabelId: 'MODEL AI PUBLIK · ARSITEKTUR MoE (TANPA APP LOKAL)',
    kindLabelEn: 'PUBLIC AI MODELS · MoE ROUTER (NO LOCAL APP)',
    name: 'CALO',
    taglineId: 'Gerbang model AI publik berbasis Mixture-of-Experts dengan 5 persona spesialis.',
    taglineEn: 'Hosted public Mixture-of-Experts AI gateway with 5 specialist personas.',
    summaryId:
      'CALO tidak dibagikan sebagai aplikasi lokal. Kami menyediakannya murni sebagai layanan model AI publik (web playground & API OpenAI-compatible) dengan kunci tamu gratis 6 RPM / 30 req per hari dan auto-failover.',
    summaryEn:
      'CALO is not distributed as a local app. We operate it strictly as a hosted public AI model service (web playground & OpenAI-compatible API) with free 6 RPM / 30 daily guest keys and automatic failover.',
    runtimeId: 'Hosted Public API (/api/calo/v1) · 5 Jalur Spesialis MoE',
    runtimeEn: 'Hosted Public API (/api/calo/v1) · 5 MoE Specialist Lanes',
    route: 'products/calo',
    ctaId: 'Uji Playground CALO',
    ctaEn: 'Try CALO Playground',
    artSrc: '/brand/pack/art-calo-moe-switchboard-4x3.png',
    artAltId: 'Ilustrasi risograph CALO router MoE 5 jalur spesialis',
    artAltEn: 'CALO 5-lane MoE switchboard risograph illustration',
  },
  {
    id: 'services',
    index: 'DISCIPLINES 01—04',
    kind: 'service',
    kindLabelId: 'LAYANAN TURUN TANGAN · 4 ARENA',
    kindLabelEn: 'HANDS-ON SERVICES · 4 PLAYGROUNDS',
    name: 'CONNECT · HOST · BUILD · RUN',
    taglineId: 'Dari rapihin jaringan kantor, bangun server sendiri, bikin app, sampai jaga sistem tetap hidup.',
    taglineEn: 'From untangling office Wi-Fi and private Linux servers to custom software and calm operations.',
    summaryId:
      'CONNECT membereskan routing & Wi-Fi; HOST membangun rumah server & self-hosting sendiri; BUILD merakit web app & otomasi; RUN menjaga deploy, monitoring, dan backup benar-benar siap pulih.',
    summaryEn:
      'CONNECT fixes routing and Wi-Fi; HOST sets up private servers you own; BUILD crafts custom web apps and automations; RUN maintains repeatable deploys, early alerts, and tested backups.',
    runtimeId: 'Project Scoping → Blueprint → Handover Bersih',
    runtimeEn: 'Project Scoping → Blueprint → Clean Handover',
    route: 'services',
    ctaId: 'Lihat 4 Arena Layanan',
    ctaEn: 'Explore 4 Service Disciplines',
  },
  {
    id: 'operations',
    index: 'INTERNAL OPS',
    kind: 'operations',
    kindLabelId: 'KONSOL OPERASI · RBAC TERPROTEKSI',
    kindLabelEn: 'OPERATIONS CONSOLE · RBAC PROTECTED',
    name: 'ADMIN CONSOLE',
    taglineId: 'Meja kerja internal untuk triage inquiry masuk, catatan privat, dan progres proyek.',
    taglineEn: 'Internal command desk for incoming inquiry triage, private notes, and project delivery.',
    summaryId:
      'Setiap brief yang dikirim lewat halaman Kontak otomatis tercatat dengan kode REF, lalu dikelola oleh admin terverifikasi menjadi proyek aktif lengkap dengan milestone, tugas, dan jejak aktivitas.',
    summaryEn:
      'Every brief sent from Contact is recorded with a REF code, then triaged by verified admins into active projects with milestones, tasks, and an append-only activity log.',
    runtimeId: 'Firebase Auth + Default-Deny RBAC · Adapter Portabel',
    runtimeEn: 'Firebase Auth + Default-Deny RBAC · Portable Adapter',
    route: 'admin',
    ctaId: 'Masuk Konsol Admin',
    ctaEn: 'Open Admin Console',
  },
] as const

export const CALO_MOE_PROFILES: readonly CaloMoeProfile[] = [
  {
    alias: 'calo-kilat',
    lane: 'moe-express-01',
    specialtyId: 'Sintesis Kilat & Jawaban Padat',
    specialtyEn: 'Express Synthesis & Rapid Answers',
    bestForId: 'Rangkuman cepat, penamaan ide, dan pengecekan ringkas tanpa basa-basi.',
    bestForEn: 'Crisp summaries, quick checks, and low-latency ideation without fluff.',
  },
  {
    alias: 'joki-naskah',
    lane: 'moe-craft-02',
    specialtyId: 'Editorial Copy & Komunikasi Manusiawi',
    specialtyEn: 'Editorial Copycraft & Human Tone',
    bestForId: 'Merapikan email klien, pengumuman maintenance, dan pitch agar bebas bau template.',
    bestForEn: 'Polishing client emails, maintenance notices, and landing copy so it sounds human.',
  },
  {
    alias: 'dukun-kode',
    lane: 'moe-reasoning-03',
    specialtyId: 'Nalar Teknis & Bedah Bug Mendalam',
    specialtyEn: 'Deep Technical Reasoning & Diagnostics',
    bestForId: 'Analisis akar error Go, TypeScript, Linux, reverse proxy, dan konfigurasi MikroTik.',
    bestForEn: 'Root-cause triage for Go, TypeScript, Linux, reverse proxies, and MikroTik configs.',
  },
  {
    alias: 'adem-adab',
    lane: 'moe-counsel-04',
    specialtyId: 'Komunikasi Tenang & Penjaga Etika',
    specialtyEn: 'Calm Counsel & Privacy Ethics',
    bestForId: 'Menjawab komplain pelanggan yang memanas dan menilai batas etika/privasi fitur.',
    bestForEn: 'De-escalating tough customer threads and evaluating privacy boundaries cleanly.',
  },
  {
    alias: 'penipu-halu',
    lane: 'moe-audit-05',
    specialtyId: 'Satire Audit Klaim & Detektor Halu',
    specialtyEn: 'Satire Hype & Hallucination Auditor',
    bestForId: 'Membongkar jargon kosong, angka ngarang, dan celah logika dengan jenaka tapi tetap jujur.',
    bestForEn: 'Stress-testing overhyped pitches and shaky claims with wit and strict pro-truth ethics.',
  },
] as const

export const USER_ONBOARDING_STEPS: readonly OnboardingStepItem[] = [
  {
    id: 'usr-01-orient',
    stepNumber: '01',
    titleId: 'Kenali Peta Bengkel & Pintasan Cepat',
    titleEn: 'Orient Yourself & Use Quick Jump',
    narrativeId:
      'Masuk ke AVATAR tidak perlu bingung cari menu tersembunyi. Semua pintu utama ada di bilah atas (Produk, Layanan, Lokakarya, Tentang), bahasa ID/EN bisa diganti kapan saja, dan tema terang/gelap mengikuti kenyamanan mata lo.',
    narrativeEn:
      'No labyrinth menus here. All four primary sections sit in the top bar (Products, Services, Workshop, About), ID/EN language switches cleanly on any page, and light/dark themes persist automatically.',
    technicalPointsId: [
      'Tekan tombol garis miring (/) di keyboard dari halaman mana saja untuk membuka panel Quick Jump.',
      'Ganti bahasa lewat tombol EN / ID di kanan atas; preferensi disimpan lewat cookie avatar_locale.',
      'Ganti mode terang atau gelap lewat ikon bulan/matahari; preferensi tersimpan di avatar_theme.',
    ],
    technicalPointsEn: [
      'Press the slash key (/) on any page to launch the Quick Jump command palette.',
      'Switch between EN and ID from the top-right toggle; preference persists via avatar_locale.',
      'Toggle light/dark paper surfaces anytime; preference persists via avatar_theme.',
    ],
    actionHref: 'products',
    actionLabelId: 'Lihat Rak Produk',
    actionLabelEn: 'Browse Product Shelf',
  },
  {
    id: 'usr-02-radar-eisp',
    stepNumber: '02',
    titleId: 'Coba Langsung Meja Kerja RADAR & Simulator E-ISP',
    titleEn: 'Test Live RADAR & E-ISP Workbenches',
    narrativeId:
      'Sebelum ngobrol panjang soal jaringan atau RT/RW Net, lo bisa langsung klik-klik meja uji interaktif kami. Lihat bagaimana RADAR memetakan perangkat MikroTik tanpa ngintip isi chat, lalu lihat bagaimana E-ISP mencetak QRIS dan membuka isolir otomatis.',
    narrativeEn:
      'Before booking a call about your network or community ISP, try the live browser workbenches yourself. Inspect how RADAR maps MikroTik activity cleanly, then simulate E-ISP QRIS settlement and auto-restore.',
    technicalPointsId: [
      'Di halaman RADAR: uji filter perangkat, pantau grafik trafik per jam, dan ekspor laporan cepat.',
      'Di halaman E-ISP: coba sinkronisasi pelanggan dari RADAR, cetak payload QRIS EMVCo, salin pesan WA sopan, dan unduh skrip .rsc.',
      'Keduanya berjalan offline-friendly dengan mesin analitik dan ledger deterministik saat daemon lokal belum tersambung.',
    ],
    technicalPointsEn: [
      'On RADAR: filter devices, inspect hourly traffic rhythm, and export clean usage snapshots.',
      'On E-ISP: sync subscribers from RADAR, generate EMVCo QRIS payloads, copy polite WhatsApp notices, and export .rsc scripts.',
      'Both tools operate offline-first with full deterministic simulation when no local router daemon is attached.',
    ],
    actionHref: 'products/e-isp',
    actionLabelId: 'Coba RADAR × E-ISP',
    actionLabelEn: 'Try RADAR × E-ISP',
  },
  {
    id: 'usr-03-calo',
    stepNumber: '03',
    titleId: 'Cetak Kunci Tamu & Panggil Model Publik CALO MoE',
    titleEn: 'Mint a Guest Key & Call Public CALO MoE Models',
    narrativeId:
      'Butuh coba model AI publik tanpa ribet daftar kartu kredit? Buka halaman CALO, cetak kunci tamu gratis sekali klik, lalu pilih salah satu dari 5 persona spesialis MoE yang paling cocok dengan tugas lo—baik langsung di browser maupun lewat SDK OpenAI-compatible.',
    narrativeEn:
      'Want to test public AI models without credit card traps? Open CALO, mint a free guest key in one click, and pick whichever of the 5 MoE specialist personas fits your task—in the browser or via any OpenAI-compatible SDK.',
    technicalPointsId: [
      'CALO murni layanan model AI publik (tidak perlu instal aplikasi lokal).',
      'Kuota publik adil: 6 permintaan/menit (RPM) dan 30 permintaan/hari per kunci tamu dengan header X-RateLimit-* transparan.',
      'Coba saklar "Simulasi Jalur Utama Tumbang" untuk melihat auto-failover MoE bekerja secara langsung.',
    ],
    technicalPointsEn: [
      'CALO is strictly a hosted public AI model service (no local software download required).',
      'Fair public tier: 6 RPM and 30 requests/day per guest key with transparent X-RateLimit-* headers.',
      'Flip the primary-lane outage toggle to watch automatic MoE failover in real time.',
    ],
    actionHref: 'products/calo',
    actionLabelId: 'Buka Playground CALO',
    actionLabelEn: 'Open CALO Playground',
    snippetLabelId: 'Contoh panggilan cepat endpoint publik CALO MoE (cURL)',
    snippetLabelEn: 'Quick public CALO MoE API call example (cURL)',
    snippet: `curl -X POST https://avatar.net.id/api/calo/v1/chat/completions \\\n  -H "Content-Type: application/json" \\\n  -H "Authorization: Bearer calo-guest-public" \\\n  -d '{"model":"dukun-kode","messages":[{"role":"user","content":"Cek kenapa Nginx melempar 502 saat beban naik."}]}'`,
  },
  {
    id: 'usr-04-brief',
    stepNumber: '04',
    titleId: 'Lempar Brief Proyek & Simpan Kode Referensi (REF)',
    titleEn: 'Submit a Scoped Brief & Save Your REF Code',
    narrativeId:
      'Punya jaringan ngambek, server berantakan, atau butuh bikin alat custom? Masuk ke halaman Kontak, pilih jenis pengajuan dan topik terdekat, lalu ceritakan masalahnya dengan bahasa manusia biasa. Tidak perlu dokumen tender 50 halaman.',
    narrativeEn:
      'Dealing with moody Wi-Fi, an unruly Linux server, or a custom tool idea? Open Contact, pick the closest topic, and explain what is actually happening in plain language—no 50-page RFP required.',
    technicalPointsId: [
      'Validasi server-side di /api/inquiries lengkap dengan proteksi anti-bot honeypot & rate-limit.',
      'Begitu terkirim, sistem mencatat inquiry baru dengan status "new" dan menampilkan kode pelacakan REF // AVT-....',
      'Jika jaringan sedang ketat, tombol "Buka draf email" dan "Salin draf brief" selalu siap sebagai cadangan instan.',
    ],
    technicalPointsEn: [
      'Server-side validation at /api/inquiries enforces clean schemas, anti-bot honeypot, and rate limiting.',
      'Upon submission, your inquiry is logged as "new" and returns a unique tracking code (REF // AVT-...).',
      'Need to use your own email client? "Open email draft" and "Copy brief" are always one click away.',
    ],
    actionHref: 'contact',
    actionLabelId: 'Buka Formulir Kontak',
    actionLabelEn: 'Open Contact Form',
  },
  {
    id: 'usr-05-delivery',
    stepNumber: '05',
    titleId: 'Review Ruang Lingkup, Eksekusi & Serah Terima Bersih',
    titleEn: 'Scope Alignment, Execution & Clean Handover',
    narrativeId:
      'Tim AVATAR membalas langsung ke email lo dengan pemetaan masalah, opsi pengerjaan, dan estimasi realistis. Setelah sepakat, proyek dijalankan secara transparan dan diakhiri dengan dokumentasi rapi supaya tim lo benar-benar memegang kendali penuh.',
    narrativeEn:
      'Our bench replies directly to your email with a crisp problem map, execution options, and realistic timelines. Once aligned, we build cleanly and finish with plain-language documentation so your team truly owns the result.',
    technicalPointsId: [
      'Setiap keputusan arsitektur dan konfigurasi dicatat dalam catatan serah terima tanpa jargon membingungkan.',
      'Tidak ada kunci sandera vendor—akses repo, server, router, dan backup tetap menjadi milik klien.',
    ],
    technicalPointsEn: [
      'Every architecture decision and config is captured in plain-language handover notes.',
      'Zero vendor hostage-taking—repos, servers, routers, and backups remain 100% under client ownership.',
    ],
    actionHref: 'workshop',
    actionLabelId: 'Baca Catatan Lokakarya',
    actionLabelEn: 'Read Workshop Field Notes',
  },
] as const

export const ADMIN_ONBOARDING_STEPS: readonly OnboardingStepItem[] = [
  {
    id: 'adm-01-access',
    stepNumber: '01',
    titleId: 'Pintu Masuk Konsol Admin & Autentikasi Google',
    titleEn: 'Admin Console Entry & Google Sign-In',
    narrativeId:
      'Konsol operasi internal tidak dipajang mencolok di bilah navigasi publik supaya pengalaman pengunjung tetap bersih. Operator dapat masuk langsung lewat rute /[locale]/admin atau melalui pintasan Quick Jump (tekan / lalu pilih kode AD).',
    narrativeEn:
      'The internal operations console stays out of the public top nav so visitors see a focused site. Operators enter directly via /[locale]/admin or by pressing / for Quick Jump and picking code AD.',
    technicalPointsId: [
      'Autentikasi menggunakan Firebase Google Auth; sesi dicek otomatis setiap kali konsol dibuka.',
      'Halaman admin memasang meta robots noindex/nofollow agar tidak terindeks mesin pencari publik.',
      'Akun yang belum terdaftar di daftar admin akan berhenti aman di gerbang "Access Restricted · RBAC".',
    ],
    technicalPointsEn: [
      'Authentication runs on Firebase Google Auth with automatic session verification on mount.',
      'The admin route sets robots noindex/nofollow so internal screens stay out of search indices.',
      'Any unapproved Google account stops cleanly at the "Access Restricted · RBAC" gate.',
    ],
    actionHref: 'admin',
    actionLabelId: 'Buka Gerbang Admin',
    actionLabelEn: 'Open Admin Gate',
  },
  {
    id: 'adm-02-rbac',
    stepNumber: '02',
    titleId: 'Verifikasi Peran RBAC & Aturan Keamanan Firestore',
    titleEn: 'RBAC Role Verification & Firestore Security Rules',
    narrativeId:
      'Keamanan data klien adalah garis merah. Pengunjung publik hanya boleh mengirim inquiry baru (create-only) dan tidak pernah bisa membaca daftar pesan masuk. Hanya Owner atau akun dengan dokumen aktif di koleksi /admins/{uid} yang mendapat akses baca/tulis penuh.',
    narrativeEn:
      'Client data isolation is non-negotiable. Public visitors have strict create-only access to submit new inquiries and can never read, list, or edit records. Only the Owner or an active /admins/{uid} profile unlocks read/write operations.',
    technicalPointsId: [
      'Global default-deny aktif di akar firestore.rules — semua jalur yang tidak diizinkan eksplisit otomatis ditolak.',
      'Verifikasi email (email_verified == true) wajib terpenuhi sebelum aturan isAdmin() meloloskan permintaan.',
      'Untuk menambahkan operator baru: Owner membuat dokumen /admins/{uid} dengan role: "admin" dan active: true.',
    ],
    technicalPointsEn: [
      'Global default-deny sits at the root of firestore.rules—every unspecified path is automatically rejected.',
      'Verified email status (email_verified == true) is mandatory before isAdmin() grants access.',
      'To onboard a new operator: the Owner creates /admins/{uid} with role: "admin" and active: true.',
    ],
    snippetLabelId: 'Struktur dokumen profil admin di Firestore (/admins/{uid})',
    snippetLabelEn: 'Required Firestore admin profile document (/admins/{uid})',
    snippet: `{\n  "uid": "<firebase-auth-uid>",\n  "email": "operator@avatar.net.id",\n  "displayName": "Nama Operator",\n  "role": "admin",\n  "active": true\n}`,
  },
  {
    id: 'adm-03-triage',
    stepNumber: '03',
    titleId: 'Triage Inquiry Masuk & Catatan Privat Terpisah',
    titleEn: 'Incoming Inquiry Triage & Split Private Notes',
    narrativeId:
      'Di Tab 01 (Inquiry Masuk), semua pengajuan dari halaman Kontak muncul lengkap dengan kode REF, organisasi, kategori, dan budget. Ubah status alurnya secara disiplin dari new → reviewing → qualified → in_discussion → proposal_sent → accepted/archived.',
    narrativeEn:
      'In Tab 01 (Incoming Inquiries), every Contact submission arrives with its REF code, organization, category, and scope. Move items cleanly along the lifecycle: new → reviewing → qualified → in_discussion → proposal_sent → accepted/archived.',
    technicalPointsId: [
      'Setel prioritas (low / medium / high / urgent) dan assignee penanggung jawab langsung di panel detail.',
      'Gunakan subkoleksi /inquiries/{id}/notes untuk menulis catatan internal dan pengingat follow-up bertanggal.',
      'Catatan privat terisolasi penuh di level security rules agar data internal tidak pernah bercampur dengan payload publik.',
    ],
    technicalPointsEn: [
      'Assign priority (low / medium / high / urgent) and an owner directly from the triage inspector.',
      'Log private observations and dated follow-ups in the split /inquiries/{id}/notes subcollection.',
      'Private notes are isolated at the Firestore rules boundary so internal context never leaks publicly.',
    ],
  },
  {
    id: 'adm-04-projects',
    stepNumber: '04',
    titleId: 'Konversi Satu Klik ke Proyek, Tugas & Log Aktivitas',
    titleEn: 'One-Click Project Conversion, Tasks & Activity Log',
    narrativeId:
      'Begitu klien setuju lanjut, klik "Convert to Project" langsung dari panel inquiry. Sistem otomatis membuat kode proyek baru, menandai inquiry sebagai accepted, memetakan disiplin (connect / host / build / run / radar), dan memindahkan fokus ke Tab 02 (Manajemen Proyek).',
    narrativeEn:
      'Once a client approves scope, click "Convert to Project" inside the inquiry panel. The console generates a project code, marks the inquiry accepted, maps the discipline automatically, and switches to Tab 02 (Project Management).',
    technicalPointsId: [
      'Tambahkan milestone & task (todo / in_progress / review / done / blocked) lengkap dengan assignee dan tenggat.',
      'Catat perkembangan penting di Activity Log (append-only — aturan rules melarang edit ulang riwayat demi integritas audit).',
      'Gunakan tombol Refresh secara sadar (on-demand query) untuk menjaga kuota baca Firebase Spark tetap hemat.',
    ],
    technicalPointsEn: [
      'Create milestones and tasks (todo / in_progress / review / done / blocked) with assignees and due dates.',
      'Record key updates in the append-only Activity Log (Firestore rules block post-hoc edits for audit integrity).',
      'Use explicit Refresh queries instead of unbounded listeners to keep Firebase Spark free-tier read quotas lean.',
    ],
  },
  {
    id: 'adm-05-adapter',
    stepNumber: '05',
    titleId: 'Arsitektur Adapter Portabel & Verifikasi Rutin',
    titleEn: 'Portable Adapter Architecture & Routine Verification',
    narrativeId:
      'UI admin dan logika domain tidak pernah dikunci mati ke satu vendor database. Seluruh operasi melewati antarmuka repository (@avatar/db), sehingga jika suatu hari AVATAR ingin pindah ke PostgreSQL atau self-hosted DB, cukup pasang adapter baru tanpa merombak layar admin.',
    narrativeEn:
      'Admin UI and domain logic never lock tightly to a single database vendor. All operations go through clean repository interfaces, so migrating from Firebase MVP to PostgreSQL or another self-hosted backend requires only a new adapter.',
    technicalPointsId: [
      'Jalankan unit test domain & repository sebelum rilis untuk memastikan validasi status dan kalkulasi tetap konsisten.',
      'Audit aturan firestore.rules setiap kali mengubah skema dokumen atau peran akses.',
      'Pastikan secret kunci API atau kredensial admin selalu berada di environment server, tidak pernah di repositori.',
    ],
    technicalPointsEn: [
      'Run pure domain and repository unit tests before shipping to guarantee schema and workflow parity.',
      'Audit firestore.rules whenever document fields or role checks evolve.',
      'Keep runtime API credentials strictly in server environment variables, never committed to source.',
    ],
    snippetLabelId: 'Checklist perintah verifikasi cepat dari akar monorepo',
    snippetLabelEn: 'Quick verification commands from monorepo root',
    snippet: `npm run test:web\nnpm run lint\nnpm run build`,
  },
] as const

export const BRAND_COLOR_TOKENS: readonly BrandColorToken[] = [
  {
    id: 'merah',
    name: 'Sang Saka Merah',
    hex: '#CE1126',
    cssVar: '--merah',
    roleId: 'Aksen utama 10% · Split-A atas, sorotan miring 22°, tombol & penanda aktif.',
    roleEn: '10% high-intent accent · Split-A upper half, 22° highlights, active indicators.',
    swatchBg: '#CE1126',
    swatchFg: '#FFFFFF',
  },
  {
    id: 'paper',
    name: 'Archival Paper',
    hex: '#FAF9F7',
    cssVar: '--paper',
    roleId: 'Kanvas dominan 60% mode terang · Hangat, bersih, nyaman dibaca panjang.',
    roleEn: '60% dominant light canvas · Warm archival paper tuned for long-form legibility.',
    swatchBg: '#FAF9F7',
    swatchFg: '#111214',
  },
  {
    id: 'perak',
    name: 'Perak Kapur',
    hex: '#E6E2D8',
    cssVar: '--perak',
    roleId: 'Permukaan struktural & belahan bawah Split-A agar putih tetap tegas di atas kertas.',
    roleEn: 'Structural pearl-silver & lower Split-A half so white stays crisp on light paper.',
    swatchBg: '#E6E2D8',
    swatchFg: '#111214',
  },
  {
    id: 'ink',
    name: 'Pitch Ink',
    hex: '#111214',
    cssVar: '--ink',
    roleId: 'Tinta tipografi utama, kontur emblem, dan kanvas gelap editorial (#0F1012).',
    roleEn: 'Primary typography ink, emblem contours, and dark-mode slate canvas (#0F1012).',
    swatchBg: '#111214',
    swatchFg: '#FAF9F7',
  },
] as const

export const BRAND_ASSET_MANIFEST: readonly BrandAssetItem[] = [
  // LOGOS & MARKS
  {
    id: 'logo-mark-std',
    accession: 'AVT-LOG-01',
    category: 'logos',
    product: 'avatar',
    titleId: 'Emblem Split-A — Merah & Perak (Light)',
    titleEn: 'Split-A Emblem — Crimson & Silver (Light)',
    captionId: 'Logo simbol resmi AVATAR transparan untuk latar terang, dokumen, dan slide.',
    captionEn: 'Official transparent AVATAR symbol for light surfaces, decks, and documentation.',
    usageId: 'Gunakan di atas latar putih/kertas (#FAF9F7). Jaga ruang kosong minimal 25% di sekeliling.',
    usageEn: 'Use on light paper backgrounds (#FAF9F7). Preserve at least 25% clear space around the mark.',
    dimensions: '512 × 512 px',
    width: 512,
    height: 512,
    aspectClass: 'is-square',
    defaultSurface: 'paper',
    src: '/brand/pack/avatar-mark-merah-perak-512.png',
    filename: 'avatar-mark-merah-perak-512.png',
    format: 'PNG-32 (Alpha)',
  },
  {
    id: 'logo-mark-dark',
    accession: 'AVT-LOG-02',
    category: 'logos',
    product: 'avatar',
    titleId: 'Emblem Split-A — Reversed (Dark)',
    titleEn: 'Split-A Emblem — Reversed (Dark)',
    captionId: 'Varian kontras tinggi dengan palang rute putih untuk permukaan gelap & terminal.',
    captionEn: 'High-contrast reversed emblem with white route crossbar for dark UI and terminals.',
    usageId: 'Ideal untuk latar tinta gelap (#111214 / #0F1012), header gelap, atau avatar Discord/GitHub.',
    usageEn: 'Ideal for dark slate canvases (#111214 / #0F1012), dark headers, and developer profiles.',
    dimensions: '512 × 512 px',
    width: 512,
    height: 512,
    aspectClass: 'is-square',
    defaultSurface: 'ink',
    src: '/brand/pack/avatar-mark-dark-512.png',
    filename: 'avatar-mark-dark-512.png',
    format: 'PNG-32 (Alpha)',
  },
  {
    id: 'logo-mark-mono',
    accession: 'AVT-LOG-03',
    category: 'logos',
    product: 'avatar',
    titleId: 'Emblem Split-A — Monokrom Tinta',
    titleEn: 'Split-A Emblem — Monochrome Ink',
    captionId: 'Versi satu warna hitam pekat untuk cetak struk thermal, stempel, dan dokumen legal.',
    captionEn: 'Single-color pitch-ink mark for thermal receipts, stamps, and monochrome print.',
    usageId: 'Dipakai saat media cetak hanya mendukung satu tinta atau laser hitam-putih.',
    usageEn: 'Use whenever print output is limited to single-color ink or monochrome laser.',
    dimensions: '512 × 512 px',
    width: 512,
    height: 512,
    aspectClass: 'is-square',
    defaultSurface: 'alpha',
    src: '/brand/pack/avatar-mark-mono-ink-512.png',
    filename: 'avatar-mark-mono-ink-512.png',
    format: 'PNG-32 (Alpha)',
  },
  {
    id: 'logo-lockup-light',
    accession: 'AVT-LOG-04',
    category: 'logos',
    product: 'avatar',
    titleId: 'Lockup Horizontal — Mode Terang',
    titleEn: 'Horizontal Lockup — Light Mode',
    captionId: 'Kombinasi emblem Split-A + tipografi AVATAR. + deskriptor 06°S berlatar transparan.',
    captionEn: 'Full Split-A mark + AVATAR. wordmark + 06°S descriptor on transparent alpha.',
    usageId: 'Untuk kop proposal, header dokumentasi, README, dan presentasi klien berlatar terang.',
    usageEn: 'For proposal headers, documentation banners, READMEs, and light presentation decks.',
    dimensions: '1200 × 320 px',
    width: 1200,
    height: 320,
    aspectClass: 'is-lockup',
    defaultSurface: 'paper',
    src: '/brand/pack/avatar-lockup-horizontal-light.png',
    filename: 'avatar-lockup-horizontal-light.png',
    format: 'PNG-32 (Alpha)',
  },
  {
    id: 'logo-lockup-dark',
    accession: 'AVT-LOG-05',
    category: 'logos',
    product: 'avatar',
    titleId: 'Lockup Horizontal — Mode Gelap',
    titleEn: 'Horizontal Lockup — Dark Mode',
    captionId: 'Lockup horizontal reversed siap tempel di slide gelap, video, dan konsol internal.',
    captionEn: 'Reversed horizontal lockup ready for dark slides, video overlays, and internal consoles.',
    usageId: 'Pastikan kontras latar minimal #18191D atau lebih gelap agar teks tetap tajam.',
    usageEn: 'Place on #18191D or darker backgrounds to preserve clean typographic contrast.',
    dimensions: '1200 × 320 px',
    width: 1200,
    height: 320,
    aspectClass: 'is-lockup',
    defaultSurface: 'ink',
    src: '/brand/pack/avatar-lockup-horizontal-dark.png',
    filename: 'avatar-lockup-horizontal-dark.png',
    format: 'PNG-32 (Alpha)',
  },
  {
    id: 'logo-lockup-stacked',
    accession: 'AVT-LOG-06',
    category: 'logos',
    product: 'avatar',
    titleId: 'Lockup Poster Persegi — 06°S Edition',
    titleEn: 'Stacked Square Lockup — 06°S Edition',
    captionId: 'Kartu identitas persegi dengan garis atas Sang Saka dan motto resmi AVATAR.',
    captionEn: 'Archival square lockup card featuring the crimson horizon bar and official AVATAR motto.',
    usageId: 'Cocok untuk foto profil akun organisasi, sampul folder proyek, dan halaman depan PDF.',
    usageEn: 'Ideal for organization profile avatars, project folder covers, and PDF title plates.',
    dimensions: '800 × 800 px',
    width: 800,
    height: 800,
    aspectClass: 'is-square',
    defaultSurface: 'paper',
    src: '/brand/pack/avatar-lockup-stacked-800.png',
    filename: 'avatar-lockup-stacked-800.png',
    format: 'PNG-24 (Archival)',
  },

  // EDITORIAL RISOGRAPH ARTWORK
  {
    id: 'art-workshop-hero',
    accession: 'AVT-ART-01',
    category: 'editorial',
    product: 'avatar',
    titleId: 'Risograph Plate 01 — Meja Oprek 06°S',
    titleEn: 'Risograph Plate 01 — The 06°S Workshop Bench',
    captionId: 'Ilustrasi editorial utama AVATAR: rak router, osiloskop, cetak biru, kopi panas, dan pita merah 22°.',
    captionEn: 'Primary AVATAR editorial print: router stack, oscilloscope, blueprints, coffee, and 22° crimson band.',
    usageId: 'Banner hero halaman About, sampul proposal, dan latar artikel blog/dokumentasi.',
    usageEn: 'About page hero plate, proposal covers, and editorial documentation headers.',
    dimensions: '1376 × 768 px',
    width: 1376,
    height: 768,
    aspectClass: 'is-wide',
    defaultSurface: 'paper',
    src: '/brand/pack/art-avatar-workshop-16x9.png',
    filename: 'art-avatar-workshop-16x9.png',
    format: 'PNG-24 (Archival)',
  },
  {
    id: 'art-radar-sonar',
    accession: 'AVT-ART-02',
    category: 'editorial',
    product: 'radar',
    titleId: 'Risograph Plate 02 — RADAR Network Sonar',
    titleEn: 'Risograph Plate 02 — RADAR Network Sonar',
    captionId: 'Cetak risograph konsentris untuk produk RADAR: cincin radar, simpul router, dan sapuan merah 22°.',
    captionEn: 'Concentric risograph print for RADAR: sonar rings, router topology nodes, and 22° crimson sweep.',
    usageId: 'Pendamping materi presentasi RADAR, dokumentasi teknis MikroTik, dan thumbnail rilis.',
    usageEn: 'Companion artwork for RADAR decks, MikroTik guides, and release thumbnails.',
    dimensions: '1200 × 896 px',
    width: 1200,
    height: 896,
    aspectClass: 'is-4-3',
    defaultSurface: 'paper',
    src: '/brand/pack/art-radar-sonar-4x3.png',
    filename: 'art-radar-sonar-4x3.png',
    format: 'PNG-24 (Archival)',
  },
  {
    id: 'art-eisp-billing',
    accession: 'AVT-ART-03',
    category: 'editorial',
    product: 'e-isp',
    titleId: 'Risograph Plate 03 — E-ISP Field Ledger',
    titleEn: 'Risograph Plate 03 — E-ISP Field Ledger',
    captionId: 'Visual editorial E-ISP: matriks QRIS geometris, pita buku kas lipat, kabel patch, dan laptop lapangan.',
    captionEn: 'E-ISP editorial print: geometric QR matrix, folded ledger tape, patch cables, and field laptop.',
    usageId: 'Materi edukasi operator RT/RW Net, panduan kasir QRIS, dan kartu fitur produk.',
    usageEn: 'Community ISP onboarding guides, QRIS billing explainers, and product showcase cards.',
    dimensions: '1200 × 896 px',
    width: 1200,
    height: 896,
    aspectClass: 'is-4-3',
    defaultSurface: 'paper',
    src: '/brand/pack/art-eisp-billing-4x3.png',
    filename: 'art-eisp-billing-4x3.png',
    format: 'PNG-24 (Archival)',
  },
  {
    id: 'art-calo-moe',
    accession: 'AVT-ART-04',
    category: 'editorial',
    product: 'calo',
    titleId: 'Risograph Plate 04 — CALO 5-Lane MoE Switchboard',
    titleEn: 'Risograph Plate 04 — CALO 5-Lane MoE Switchboard',
    captionId: 'Diagram risograph prisma input yang bercabang ke 5 jalur spesialis MoE lengkap dengan busur failover merah.',
    captionEn: 'Risograph diagram of a prism splitting one prompt into 5 MoE specialist lanes with crimson failover arc.',
    usageId: 'Dokumentasi arsitektur CALO MoE publik, pengantar API /v1, dan materi teknis.',
    usageEn: 'Public CALO MoE architecture explainers, /v1 API intros, and technical announcements.',
    dimensions: '1200 × 896 px',
    width: 1200,
    height: 896,
    aspectClass: 'is-4-3',
    defaultSurface: 'paper',
    src: '/brand/pack/art-calo-moe-switchboard-4x3.png',
    filename: 'art-calo-moe-switchboard-4x3.png',
    format: 'PNG-24 (Archival)',
  },
  {
    id: 'art-journey-flow',
    accession: 'AVT-ART-05',
    category: 'editorial',
    product: 'avatar',
    titleId: 'Risograph Plate 05 — Alur Pengalaman User ke Admin',
    titleEn: 'Risograph Plate 05 — End-to-End User to Admin Flow',
    captionId: 'Poster horizontal 4 tahap: Eksplorasi → Uji Meja Kerja → Amplop Brief → Grid Operasi Admin.',
    captionEn: 'Four-stage horizontal poster: Discovery → Workbench Dial → Stamped Brief → Admin Operations Grid.',
    usageId: 'Ilustrasi pembuka panduan onboarding, SOP tim internal, dan materi penjelasan klien.',
    usageEn: 'Onboarding chapter artwork, internal team SOPs, and client kick-off decks.',
    dimensions: '1376 × 768 px',
    width: 1376,
    height: 768,
    aspectClass: 'is-wide',
    defaultSurface: 'paper',
    src: '/brand/pack/art-avatar-journey-16x9.png',
    filename: 'art-avatar-journey-16x9.png',
    format: 'PNG-24 (Archival)',
  },
  {
    id: 'art-collector-emblem',
    accession: 'AVT-ART-06',
    category: 'editorial',
    product: 'avatar',
    titleId: 'Risograph Plate 06 — Monolit Split-A Edisi Kolektor',
    titleEn: 'Risograph Plate 06 — Split-A Monolith Collector Print',
    captionId: 'Cetakan risograph persegi bertekstur kertas arsip dengan tanda registrasi cetak CMYK.',
    captionEn: 'Square collector risograph monolith on textured archival stock with printmaker registration marks.',
    usageId: 'Sampul buku panduan, poster cetak, merchandise stiker, dan avatar edisi khusus.',
    usageEn: 'Handbook covers, printed posters, workshop stickers, and special-edition avatars.',
    dimensions: '1024 × 1024 px',
    width: 1024,
    height: 1024,
    aspectClass: 'is-square',
    defaultSurface: 'paper',
    src: '/brand/pack/art-avatar-collector-emblem-1x1.png',
    filename: 'art-avatar-collector-emblem-1x1.png',
    format: 'PNG-24 (Archival)',
  },

  // APP & SERVICE ICONS
  {
    id: 'app-icon-avatar',
    accession: 'AVT-APP-01',
    category: 'apps',
    product: 'avatar',
    titleId: 'App Icon — AVATAR Web & Admin Console',
    titleEn: 'App Icon — AVATAR Web & Admin Console',
    captionId: 'Ikon peluncur 512px (juga terpasang di manifest PWA) dengan pita merah atas & Split-A.',
    captionEn: '512px launcher icon (also wired into the PWA manifest) with crimson horizon and Split-A.',
    usageId: 'Ikon home screen PWA, shortcut desktop Admin Console, dan integrasi OAuth/bot.',
    usageEn: 'PWA home-screen launcher, desktop Admin Console shortcut, and OAuth/integration icons.',
    dimensions: '512 × 512 px',
    width: 512,
    height: 512,
    aspectClass: 'is-square',
    defaultSurface: 'alpha',
    src: '/brand/pack/app-icon-avatar-512.png',
    filename: 'app-icon-avatar-512.png',
    format: 'PNG-32 (Alpha)',
  },
  {
    id: 'app-icon-radar',
    accession: 'AVT-APP-02',
    category: 'apps',
    product: 'radar',
    titleId: 'App Icon — RADAR Network Analytics',
    titleEn: 'App Icon — RADAR Network Analytics',
    captionId: 'Ikon aplikasi desktop/tray RADAR dengan cincin sonar presisi dan sapuan merah 22°.',
    captionEn: 'RADAR desktop/tray launcher icon featuring precision sonar rings and a 22° crimson sweep.',
    usageId: 'Ikon shortcut desktop RADAR lokal, taskbar daemon, dan repositori rilis.',
    usageEn: 'Local RADAR desktop shortcut, daemon tray icon, and release repository avatar.',
    dimensions: '512 × 512 px',
    width: 512,
    height: 512,
    aspectClass: 'is-square',
    defaultSurface: 'alpha',
    src: '/brand/pack/app-icon-radar-512.png',
    filename: 'app-icon-radar-512.png',
    format: 'PNG-32 (Alpha)',
  },
  {
    id: 'app-icon-eisp',
    accession: 'AVT-APP-03',
    category: 'apps',
    product: 'e-isp',
    titleId: 'App Icon — E-ISP Portable Billing',
    titleEn: 'App Icon — E-ISP Portable Billing',
    captionId: 'Ikon aplikasi kasir E-ISP berlatar kertas arsip dengan sudut QR dan selendang merah 22°.',
    captionEn: 'E-ISP billing app icon on archival paper with geometric QR corners and crimson diagonal sash.',
    usageId: 'Ikon aplikasi billing di laptop/STB operator ISP, shortcut kasir QRIS, dan invoice.',
    usageEn: 'Operator laptop/STB launcher icon, QRIS cashier shortcut, and invoice branding.',
    dimensions: '512 × 512 px',
    width: 512,
    height: 512,
    aspectClass: 'is-square',
    defaultSurface: 'alpha',
    src: '/brand/pack/app-icon-eisp-512.png',
    filename: 'app-icon-eisp-512.png',
    format: 'PNG-32 (Alpha)',
  },
  {
    id: 'app-icon-calo',
    accession: 'AVT-APP-04',
    category: 'apps',
    product: 'calo',
    titleId: 'App Icon — CALO Public MoE AI Gateway',
    titleEn: 'App Icon — CALO Public MoE AI Gateway',
    captionId: 'Ikon layanan publik CALO MoE menampilkan 5 jalur spesialis dan garis failover aktif.',
    captionEn: 'CALO Public MoE service icon depicting 5 specialist lanes and the active failover link.',
    usageId: 'Ikon bookmark web playground, katalog API publik, dan integrasi klien chat pihak ketiga.',
    usageEn: 'Web playground bookmark icon, public API directory badge, and third-party client avatar.',
    dimensions: '512 × 512 px',
    width: 512,
    height: 512,
    aspectClass: 'is-square',
    defaultSurface: 'alpha',
    src: '/brand/pack/app-icon-calo-512.png',
    filename: 'app-icon-calo-512.png',
    format: 'PNG-32 (Alpha)',
  },

  // SOCIAL & OPENGRAPH KIT
  {
    id: 'og-avatar-main',
    accession: 'AVT-SOC-01',
    category: 'social',
    product: 'avatar',
    titleId: 'OpenGraph & Social Card — AVATAR Utama',
    titleEn: 'OpenGraph & Social Card — AVATAR Main',
    captionId: 'Kartu bagikan 1200×630 berlatar terang dengan headline khas, monolit Split-A, dan daftar layanan.',
    captionEn: '1200×630 light archival share card with signature headline, Split-A monolith, and service line.',
    usageId: 'Siap pakai untuk X/Twitter, LinkedIn, pratinjau tautan WhatsApp, dan banner situs.',
    usageEn: 'Ready for X/Twitter, LinkedIn, WhatsApp link previews, and web meta tags.',
    dimensions: '1200 × 630 px',
    width: 1200,
    height: 630,
    aspectClass: 'is-wide',
    defaultSurface: 'paper',
    src: '/brand/pack/og-avatar-main-1200x630.png',
    filename: 'og-avatar-main-1200x630.png',
    format: 'PNG-24 (Archival)',
  },
  {
    id: 'og-products-suite',
    accession: 'AVT-SOC-02',
    category: 'social',
    product: 'avatar',
    titleId: 'OpenGraph & Social Card — Ekosistem Produk',
    titleEn: 'OpenGraph & Social Card — Product Ecosystem',
    captionId: 'Kartu gelap 1200×630 yang merangkum dua alat lokal (RADAR, E-ISP) + gerbang AI publik CALO MoE.',
    captionEn: '1200×630 dark share card summarizing two local field tools (RADAR, E-ISP) + public CALO MoE.',
    usageId: 'Ideal untuk rilis produk, pitch deck perkenalan AVATAR, dan banner halaman dokumentasi.',
    usageEn: 'Ideal for product launches, AVATAR overview decks, and documentation headers.',
    dimensions: '1200 × 630 px',
    width: 1200,
    height: 630,
    aspectClass: 'is-wide',
    defaultSurface: 'ink',
    src: '/brand/pack/og-products-suite-1200x630.png',
    filename: 'og-products-suite-1200x630.png',
    format: 'PNG-24 (Archival)',
  },
] as const

export interface ChecklistProgress {
  completed: number
  total: number
  percent: number
}

export function calculateChecklistProgress(
  steps: readonly { id: string }[],
  completedMap: Record<string, boolean>,
): ChecklistProgress {
  const total = steps.length
  if (total === 0) {
    return { completed: 0, total: 0, percent: 0 }
  }
  const completed = steps.reduce((acc, step) => acc + (completedMap[step.id] ? 1 : 0), 0)
  return {
    completed,
    total,
    percent: Math.round((completed / total) * 100),
  }
}

export function filterBrandAssets(
  assets: readonly BrandAssetItem[],
  category: AssetCategory,
  product: AssetProduct,
): BrandAssetItem[] {
  return assets.filter((item) => {
    const categoryMatch = category === 'all' || item.category === category
    const productMatch = product === 'all' || item.product === product
    return categoryMatch && productMatch
  })
}

export function parseOnboardingProgress(raw: string | null | undefined): Record<string, boolean> {
  if (!raw) return {}
  try {
    const parsed = JSON.parse(raw) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return {}
    const out: Record<string, boolean> = {}
    for (const [k, v] of Object.entries(parsed as Record<string, unknown>)) {
      if (typeof v === 'boolean') out[k] = v
    }
    return out
  } catch {
    return {}
  }
}

export function serializeOnboardingProgress(map: Record<string, boolean>): string {
  const clean: Record<string, boolean> = {}
  for (const [k, v] of Object.entries(map)) {
    if (v === true) clean[k] = true
  }
  return JSON.stringify(clean)
}

export function countAssetsByCategory(
  assets: readonly BrandAssetItem[],
): Record<AssetCategory, number> {
  const counts: Record<AssetCategory, number> = {
    all: assets.length,
    logos: 0,
    editorial: 0,
    apps: 0,
    social: 0,
  }
  for (const item of assets) {
    counts[item.category] += 1
  }
  return counts
}

export function getHandbookHeroCopy(locale: Locale) {
  if (locale === 'id') {
    return {
      kickerLeft: '04 / TENTANG · BUKU PANDUAN & ASET AVATAR',
      kickerRight: 'EDISI 06°S · NARASI, ONBOARDING & BRAND PACK',
      title: ['BUKAN BENGKEL', 'YANG HOBI BIKIN', '80 SLIDE.'],
      lead: 'Ini buku saku lengkap AVATAR dari nol sampai paham: siapa kami, apa saja isi ekosistemnya (dari alat lokal RADAR & E-ISP hingga model AI publik CALO berbasis MoE), bagaimana alur pengalaman user sampai onboarding admin, plus paket aset PNG resmi siap unduh.',
      summaryStrip: [
        { label: 'PRODUK LOKAL', value: 'RADAR × E-ISP', note: 'Jalan di perangkat lo' },
        { label: 'MODEL AI PUBLIK', value: 'CALO MoE', note: '5 spesialis · tanpa app lokal' },
        { label: 'ARENA LAYANAN', value: '4 DISIPLIN', note: 'Connect · Host · Build · Run' },
        { label: 'PAKET ASET PNG', value: `${BRAND_ASSET_MANIFEST.length} FILE`, note: 'Logo · Art · App · OG' },
      ],
    }
  }
  return {
    kickerLeft: '04 / ABOUT · THE AVATAR HANDBOOK & BRAND PACK',
    kickerRight: '06°S EDITION · STORY, ONBOARDING & PNG ASSETS',
    title: ['NOT ANOTHER', 'SHOP WITH AN', '80-SLIDE EGO.'],
    lead: 'The complete AVATAR field manual from first click to daily operations: who we are, everything inside the ecosystem (from local-first RADAR & E-ISP to our hosted public CALO MoE AI models), end-to-end user-to-admin onboarding, and the full downloadable PNG brand pack.',
    summaryStrip: [
      { label: 'LOCAL TOOLS', value: 'RADAR × E-ISP', note: 'Runs on your own gear' },
      { label: 'PUBLIC AI MODELS', value: 'CALO MoE', note: '5 specialists · no local app' },
      { label: 'SERVICE ARENAS', value: '4 DISCIPLINES', note: 'Connect · Host · Build · Run' },
      { label: 'PNG ASSET PACK', value: `${BRAND_ASSET_MANIFEST.length} FILES`, note: 'Logos · Art · Apps · OG' },
    ],
  }
}
