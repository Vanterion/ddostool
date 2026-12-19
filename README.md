# ddostool

Terminal multi-tool — proxy HTTP flood, raw socket attacks, amplification,
proxy harvest, CF origin discovery, nuke ALL-IN-ONE.

## Install

- Windows: `install.bat`
- Linux/mac: `chmod +x install.sh && ./install.sh`
- Docker: `cd docker && docker compose build`

## Menu

`run.bat` / `./run.sh` → select level (save/mid/high/final/super/ultra) → pick mode → target → confirm N/y → fire → loop.
 
**Vectors:** dns · ntp · memcached · cldap · ssdp · chargen

**Raw/amp require root on Linux.** Windows/mac → use WSL or Linux VM for raw.

## Requirements

- Go 1.22+
- Linux (Ubuntu 20.04+ / Alpine 3.19+) — raw + amp + h2 + cf + origin
- Windows 10+ / macOS 12+ — flood, scan, harvest, h2, cf, origin, vse

# Cr. Vanterion
# copy to proxy.txt — 1 per line
socks5://user:pass@1.2.3.4:1080
socks5://user:pass@5.6.7.8:1080
http://9.10.11.12:8080
http://13.14.15.16:3128
## License

MIT — © Cr. Vanterion
## CLI
# ddostool

(TH)
เครื่องมืออเนกประสงค์สำหรับใช้งานผ่านเทอร์มินัล (Terminal multi-tool) — รองรับทั้งการทำ HTTP flood ผ่านพร็อกซี, การโจมตีด้วย raw socket, การโจมตีแบบขยายผล (amplification), การรวบรวมพร็อกซี, การค้นหาเซิร์ฟเวอร์ต้นทางที่อยู่หลัง Cloudflare (CF origin discovery) และอื่น ๆ อีกมากมาย ครบจบในที่เดียว

## การติดตั้ง

- Windows: `install.bat`
- Linux/mac: `chmod +x install.sh && ./install.sh`
- Docker: `cd docker && docker compose build`

## เมนูการใช้งาน

`run.bat` / `./run.sh` → เลือกระดับความรุนแรง (save/mid/high/final/super/ultra) → เลือกโหมด → ระบุเป้าหมาย → ยืนยัน (N/y) → เริ่มการโจมตี → ทำซ้ำ (loop)

## CLI 