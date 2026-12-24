<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur)

</div>

<div dir="rtl" align="right">

<a id="getting-started"></a>
# شروع کار

[برای دیدن نمودارهای اتصال، شروع کار با کابل، راه‌اندازی دوباره سرویس‌ها و خطاهای رایج، راهنمای عیب‌یابی کاربران خانگی را بخوانید.](https://github.com/Iman/caspian/wiki/Troubleshooting.fa)

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این مطلب قبلاً بخشی از README بود. تاریخ اندازه‌گیری‌ها همان تاریخ اصلی است. با این جابه‌جایی آزمون تازه‌ای انجام نشده است.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-it-is-for"></a>
## کاسپین برای چیست

کاسپین برای کسی ساخته شده که یک کانفیگ سالم از آدمی مطمئن گرفته است و می‌خواهد دستگاه‌های خانه‌اش
به اینترنت وصل شوند. لازم نیست ترمینال باز کند، گزارش برنامه (log) بخواند یا فایلی را دستی ویرایش کند.
پس از نصب، همه کارها در پنل انجام می‌شود.
[`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md)، بخش‌های 5.1 و 5.2 را ببینید.

موتور برنامه xray-core نسخه v26.11.9 است (نسخه ماژول Go برابر `v1.260327.1-0.20261109052709-676eaf66f8f0`). موتور جداگانه دانلود نمی‌شود و
داخل خود فایل برنامه است. تجزیه‌کننده لینک‌ها، بسته `share` با مجوز MIT از XTLS/libXray است.
نسخه برچسب v26.3.27 آن در `third_party/libxray-share/` نگه‌داری می‌شود و مجوزش کنار آن است.

کاسپین شانزده نوع لینک را می‌پذیرد (فهرست `supportedSchemes` در [`internal/link/link.go`](https://github.com/Iman/caspian/blob/main/internal/link/link.go)): `vless`
(همراه با REALITY)، و همچنین `vmess`، `trojan`، `ss`، `socks`، `hysteria2`، `hy2`،
`naive+https`، `mierus`، `mieru`، `juicity`، `hysteria`، `ssr`، `tuic`، `anytls` و `wireguard`. هر نوع دیگر، از جمله `snell`، با ذکر نام
رد می‌شود. فایل‌های `.conf` مربوط به WireGuard و AmneziaWG، و قالب‌های sing-box JSON و SIP008
را هم در همان کادر پیست می‌کنید.

روش‌ها و قالب‌های تازه در v0.3.0 هستند.

هشت روش دیگر را هم می‌توانید پیست و اجرا کنید: NaiveProxy، ShadowTLS، Mieru، Juicity، Hysteria 1، ShadowsocksR، Tor با پل و تونل DNS. روش‌های تازه، به جز تونل DNS، در 23 دسامبر 2026 آزمون با سرور واقعی را گذرانده‌اند. بیشتر آن‌ها از راه هات‌اسپات آزمایش نشده‌اند. [وضعیت آزمون](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#test-status) را ببینید. Tor را باید خودتان نصب کنید. کاسپین آن را همراه ندارد و دانلود هم نمی‌کند. ShadowTLS، NaiveProxy، تونل DNS و Tor ترافیک UDP را حمل نمی‌کنند. Mieru به ساعت درست نیاز دارد. ShadowsocksR حفاظت امروزی ندارد و رمز `none` آن هیچ چیزی را رمزگذاری نمی‌کند. NaiveProxy در کاسپین از Chromium استفاده نمی‌کند و شناسایی آن آسان‌تر است. `juicity-server` بسته‌های UDP را در 2048 بایت قطع می‌کند.

کانفیگ بدون رمزگذاری هم اجرا می‌شود: VLESS به سرور عمومی بدون TLS، REALITY یا VLESS Encryption، SOCKS به سرور عمومی، و ShadowsocksR با رمز `none`. پنل هشدار می‌دهد که ارائه‌دهنده اینترنت می‌تواند نام و آدرس سایت‌های بازدیدشده را ببیند، اطلاعات ورود داخل کانفیگ را کپی کند و هر صفحه‌ای را که HTTPS نیست بخواند. کانفیگی با TLS یا REALITY بخواهید. برای چنین کانفیگی، جعل SNI و تقسیم TLS پذیرفته نمی‌شود.

<a id="what-it-needs"></a>
## کاسپین به چه چیزی نیاز دارد

برای اتصال، Windows 10 نسخه 2004 (ساخت 19041) یا تازه‌تر لازم است. روی نسخه‌های قدیمی‌تر، از
1607 به بعد، کاسپین نصب می‌شود، پنل باز می‌شود و می‌گوید آن نسخه از Windows چه کاری را نمی‌تواند انجام دهد. نسخه‌های
فعلی کاسپین برای Windows 10 نسخه 2004 (ساخت 19041) یا تازه‌تر و
Windows 11 روی x64 و ARM64، برای macOS 13 یا تازه‌تر روی Intel و Apple Silicon، و برای
Linux روی x86_64، ARM64، ARMv7 و ARMv6 هستند. Android و iOS
نمی‌توانند دستگاه کاسپین باشند. گوشی‌ها و تبلت‌ها به وای‌فای کاسپین وصل می‌شوند.

[`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md) دستگاهی را ثبت کرده است که کاسپین روی آن
ساخته و اندازه‌گیری شده است: Raspberry Pi 5 Model B Rev 1.0، سیستم Debian 13
(trixie)، هسته 6.18.34+rpt-rpi-2712 aarch64، nftables 1.1.3، iw 6.9،
iproute2 6.15.0، درایور brcmfmac روی phy0 و NetworkManager که netplan آن را تنظیم می‌کند.

[`install.sh`](https://github.com/Iman/caspian/blob/main/install.sh) پیش از دست زدن به دستگاه، هر چیزی را رد می‌کند که این شرط‌ها را نداشته باشد: Linux
روی x86_64، aarch64، armv7l یا armv6l، با systemd 240 یا تازه‌تر، و اجرا با کاربر root.
هر بار که رد می‌کند، آنچه را پیدا کرده می‌گوید.

در Linux و Raspberry Pi، کاسپین یکی از دو چیدمان زیر را به کار می‌برد، یا با همان یک وای‌فای داخلی هم اینترنت می‌گیرد و هم هات‌اسپات می‌سازد. [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md)، بخش 4.7 را ببینید. در
macOS فعلاً اینترنت از کابل اترنت می‌آید و وای‌فای داخلی هات‌اسپات
می‌سازد. در Windows آداپتور وای‌فای باید از Mobile
Hotspot پشتیبانی کند.

```mermaid
flowchart LR
    subgraph modea["Mode A, measured"]
        A1["Ethernet<br/>brings the internet in"] --- A2["Built-in WiFi<br/>becomes the hotspot"]
    end
    subgraph modeb["Mode B, never run on real hardware"]
        B1["Built-in WiFi<br/>brings the internet in"] --- B2["USB adapter reporting AP support<br/>becomes the hotspot"]
    end
```

Mode B هرگز روی سخت‌افزار واقعی اجرا نشده است. `PROVENANCE.md` ثبت کرده است که دستگاه آزمایش فقط یک
وای‌فای دارد و هیچ دستگاه USB به آن وصل نیست. بنابراین همه داده‌های آزمایشی Mode B در مخزن
دستی نوشته شده‌اند و از دستگاه واقعی گرفته نشده‌اند.

استفاده از یک وای‌فای برای هر دو کار فقط وقتی ممکن است که سخت‌افزار و درایور آن اجازه دهند. در 23 دسامبر 2026 یک Raspberry Pi 5 اتصال اینترنت و هات‌اسپات را روی تنها وای‌فای داخلی خود و روی یک کانال اجرا کرد و یک گوشی از هات‌اسپات استفاده کرد.

**در اندازه‌گیری 30 اوت 2026، راه‌اندازی هات‌اسپات باعث شد دستگاه وای‌فای خودش را از دست بدهد.**
درایور `brcmfmac` دستور `iw phy phy0 interface add ap0 type __ap`
را با خطای `Input/output error (-5)` رد می‌کند، هرچند `iw list` این ترکیب را ممکن نشان می‌دهد.
پس دستگاه خودِ `wlan0` را در اختیار می‌گیرد: آن را از NetworkManager آزاد می‌کند، آدرسی را که
در شبکه خانه دارد برمی‌دارد و نوع آن را عوض می‌کند. هم رد شدن دستور و هم مراحل موفق در اختیار
گرفتن، اندازه‌گیری و در `PROVENANCE.md` ثبت شده‌اند. پنل و گزارش برنامه پیش از این کار می‌گویند چه
چیزی از دست می‌رود. آزمون: `TestTheTakeoverSaysWhatItCost`. نتیجه 23 دسامبر 2026 با این نتیجه فرق دارد. دلیل آن معلوم نشده است.

ساختن یک رابط شبکه دوم همچنان انتخاب اول است، چون وقتی کار کند هیچ هزینه‌ای برای کاربر ندارد.
راه جایگزین فقط پس از آن به کار می‌رود که انتخاب اول امتحان و رد شده باشد. تغییرهای تلاش اول
پیش از اجرای تلاش دوم کاملاً برگردانده می‌شوند.

<!-- SNI upstream credits -->

منابع جعل SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0)، همراه با WinDivert (LGPL-3.0) روی Windows x64.
[مجوزهای اشخاص ثالث، نسخه‌های منبع و قدردانی](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: راه‌اندازی و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>


<!-- English-source-sha256: bfaada8371e7415d0a69c962e94adadd9f0564bafe265491a8619ac509f909db -->
