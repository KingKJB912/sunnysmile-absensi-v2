# Kesiapan VPS

> Runbook hosting: **[HOSTING.md](HOSTING.md)**, checklist: [OPERASIONAL.md](OPERASIONAL.md).

Status: **SUDAH DEPLOYED** 19 Des 2026 → https://sunnysmile-klinik.web.id
Database tetap **Supabase**, bukan PostgreSQL lokal.

## Hasil audit VPS aktual

- Host `43.173.28.89` — Ubuntu 24.04.5 LTS
- **2 vCPU, 3.6 GB RAM, 59 GB disk (46 GB free)**
- Nginx 1.24 + Certbot aktif; UFW 22/80/443
- Situs lama: `dboindonesia.web.id` → `127.0.0.1:3000` (Next.js via PM2)
- Port **8080 kosong** → dipakai SunnySmile
- **Jangan** mengubah site `dbo` atau port 3000
- Folder deploy: `deploy/` (systemd, Nginx, install.sh, env.example)

## Rekomendasi spesifikasi

| Item | Rekomendasi |
|---|---|
| OS | Ubuntu 24.04 LTS |
| CPU | 1 vCPU |
| RAM | **1 GB** (minimum 512 MB) |
| Disk | 20 GB SSD |
| Region | Jakarta / Singapore (dekat klinik & Supabase) |
| Port | 80/443 (Caddy), SSH 22 |

RAM aplikasi Go ±20–40 MB; Caddy ±20–30 MB. Tanpa Postgres lokal, 1 GB cukup.

## Yang perlu disiapkan

1. Domain/subdomain, mis. `absensi.sunnysmile.id`, A-record ke IP VPS.
2. SSH key (bukan password).
3. `DATABASE_URL` Supabase pooler 6543.
4. `DEVICE_KEY` baru yang kuat.
5. Admin password baru.
6. Binary Linux: `dist/sunnysmile` (13.8 MB).

## Deploy ringkas

```bash
sudo useradd -r -s /usr/sbin/nologin sunnysmile
sudo mkdir -p /opt/sunnysmile /etc/sunnysmile
sudo cp sunnysmile /opt/sunnysmile/
sudo cp .env /etc/sunnysmile/env
sudo chmod 600 /etc/sunnysmile/env
sudo systemctl enable --now sunnysmile
```

systemd memakai `MemoryMax=64M`, `Restart=on-failure`, `EnvironmentFile=/etc/sunnysmile/env`.

Caddy:

```
absensi.sunnysmile.id {
    reverse_proxy 127.0.0.1:8080
}
```

## Perubahan wajib di firmware

Saat ini alat produksi sudah memakai VPS:

```c
#define API_URL "https://sunnysmile-klinik.web.id/scan"
```

Untuk uji lokal, pakai `http://IP_LAPTOP:8080/scan`. Setelah semua alat memakai
key baru, `DEVICE_KEY_LEGACY` bisa dihapus.

## Checklist keamanan

- Rotasi WiFi & device secret (pernah plaintext di `debugging.md`/`config.h`).
- Nonaktifkan `DEVICE_KEY_LEGACY` setelah semua alat di-flash ulang.
- Firewall: hanya 22, 80, 443.
- SSH key + non-root user.
- `.env` permission 600, bukan di repo.
- Backup Supabase otomatis + uji restore.
- Monitor: `systemd-cgtop`, `/healthz`, `/admin/system`.
- Ganti password admin via `/admin/security`.

## Catatan

- VPS sudah aktif; deploy memakai **Nginx existing**, bukan Caddy.
- Langkah berikutnya: isi domain di `deploy/nginx-sunnysmile.conf`, upload `deploy/`,
  jalankan `install.sh`, lalu Certbot.
- Lihat `deploy/README.md` untuk urutan lengkap.
