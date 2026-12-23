<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur)

</div>

<div dir="rtl" align="right">

<a id="getting-started"></a>
# شروع کردن



[برای نمودارهای اتصال، راه اندازی اول کابل، راه اندازی مجدد سرویس و خطاهای رایج، راهنمای عیب یابی کاربر خانگی را بخوانید.](https://github.com/Iman/caspian/wiki/Troubleshooting.fa)

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این راهنما از README موجود می آید. اندازه گیری های آن تاریخ اصلی خود را حفظ می کند. این حرکت مستندسازی اجرای آزمایشی جدیدی را گزارش نمی‌کند.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-it-is-for"></a>
## برای چیست

مخاطب کسی است که توسط شخصی که به او اعتماد دارد یک پیکربندی کار داده شده است.
و چه کسی می خواهد دستگاه های موجود در اتاق کار کنند. آنها ترمینال را باز نمی کنند،
یک گزارش را بخوانید یا یک فایل را ویرایش کنید. پس از نصب، هر عملی در قسمت انجام می شود
پانل. به [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md)، بخش‌های 5.1 و 5.2 مراجعه کنید.

موتور xray-core v26.11.9 (نسخه ماژول Go نسخه `v1.260327.1-0.20261109052709-676eaf66f8f0`) است، به جای اینکه به باینری متصل شود
دانلود شده است. تجزیه کننده پیوند اشتراکی، بسته MIT `share` از XTLS/libXray است،
عرضه شده در برچسب v26.3.27 تحت `third_party/libxray-share/` با مجوز خاص خود
در کنار آن نگه داشته شد

`supportedSchemes` در [`internal/link/link.go`](https://github.com/Iman/caspian/blob/main/internal/link/link.go) شانزده طرح را می‌پذیرد: `vless`، از جمله REALITY، به علاوه `vmess`، `trojan`، `ss`، `socks`، `hysteria2`، `hy2`، `naive+https`, `mierus`, `mieru`, `juicity`, `hysteria`, `ssr`, `tuic`، `anytls` و `wireguard`. هر چیز دیگری، از جمله `snell`، با نام رد می‌شود. فایل‌های `.conf` از WireGuard و AmneziaWG، sing-box JSON و SIP008 در همان کادر پیست می‌شوند.

روش‌ها و قالب‌های تازه در نسخه v0.3.0 هستند.

هشت روش دیگر هم پیست و اجرا می‌شوند: NaiveProxy، ShadowTLS، Mieru، Juicity، Hysteria 1، ShadowsocksR، Tor با پل و تونل DNS. روش‌های تازه، به جز تونل DNS، در 23 دسامبر 2026 در آزمایش با یک سرور واقعی موفق شدند. بیشتر آنها از راه هات‌اسپات آزمایش نشده‌اند. [وضعیت آزمایش](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#test-status) را ببینید. Tor را خودتان باید نصب کنید؛ کاسپین آن را همراه ندارد و دانلود نمی‌کند. ShadowTLS، NaiveProxy، تونل DNS و Tor ترافیک UDP را حمل نمی‌کنند. Mieru به ساعت درست نیاز دارد. ShadowsocksR حفاظت امروزی ندارد و رمز `none` در آن هیچ چیز را رمز نمی‌کند. NaiveProxy در اینجا Chromium نیست و راحت‌تر شناخته می‌شود. `juicity-server` بسته‌های UDP را به 2048 بایت کوتاه می‌کند.

کانفیگ بدون رمزگذاری هم اجرا می‌شود: VLESS به سرور عمومی بدون TLS، REALITY یا VLESS Encryption، SOCKS به سرور عمومی، و ShadowsocksR با رمز `none`. پنل هشدار می‌دهد که ارائه‌دهنده اینترنت می‌تواند نام و نشانی سایت‌هایی را که باز می‌کنید ببیند، اطلاعات ورود داخل کانفیگ را کپی کند و هر صفحه‌ای را که HTTPS نیست بخواند. کانفیگی با TLS یا REALITY بخواهید. جعل SNI و تقسیم TLS برای چنین کانفیگی رد می‌شوند.

<a id="what-it-needs"></a>
## آنچه نیاز دارد

اتصال به ویندوز 10 نسخه 2004 (بیلد 19041) یا جدیدتر نیاز دارد. روی یک بزرگتر
ویندوز برگشت به ورژن 1607 کاسپین نصب میکنه و پنل باز میشه و میگه
کاری که آن نسخه نمی تواند انجام دهد. نسخه های فعلی شامل ویندوز 10 نسخه 2004 (بیلد 19041) یا جدیدتر و
ویندوز 11 در x64 و ARM64، macOS 13 یا جدیدتر در Intel و Apple Silicon و
لینوکس در x86_64، ARM64، ARMv7 و ARMv6. اندروید و iOS
میزبان دروازه نیستند. تلفن ها و تبلت ها به عنوان مشتری به وای فای کاسپین می پیوندند.

[`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md) دستگاهی را که بوده است ثبت می کند
توسعه یافته و اندازه گیری شده بر اساس: Raspberry Pi 5 Model B Rev 1.0, Debian 13
(trixie)، هسته 6.18.34+rpt-rpi-2712 aarch64، nftables 1.1.3، iw 6.9،
iproute2 6.15.0، brcmfmac در phy0، NetworkManager ارائه شده توسط netplan.

[`install.sh`](https://github.com/Iman/caspian/blob/main/install.sh)، قبل از اینکه دستگاه را لمس کند، از هر چیزی که لینوکس نیست، امتناع می کند
در x86_64، aarch64، armv7l یا armv6l، با systemd 240 یا جدیدتر، به صورت root اجرا شود.
هر امتناع چیزی را که پیدا کرده نام می برد.

باطن لینوکس و رزبری پای از یکی از ترتیبات زیر استفاده می‌کند، یا از یک رادیوی داخلی برای اینترنت و هات‌اسپات با هم. [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md)، بخش 4.7 را ببینید. باطن macOS از اترنت سیمی برای اینترنت و از وای‌فای داخلی برای هات‌اسپات استفاده می‌کند. ویندوز از یک آداپتور وای‌فای که Mobile Hotspot را پشتیبانی می‌کند استفاده می‌کند.

```mermaid
flowchart LR
    subgraph modea["Mode A, measured"]
        A1["Ethernet<br/>brings the internet in"] --- A2["Built-in WiFi<br/>becomes the hotspot"]
    end
    subgraph modeb["Mode B, never run on real hardware"]
        B1["Built-in WiFi<br/>brings the internet in"] --- B2["USB adapter reporting AP support<br/>becomes the hotspot"]
    end
```

حالت B هرگز اجرا نشده است. `PROVENANCE.md` ثبت می کند که هدف دقیقاً دارد
یک رادیو و هیچ دستگاه USB متصل نشده است، بنابراین هر فیکسچر حالت B در درخت وجود دارد
به جای ضبط

یک رادیو برای هر دو کار فقط وقتی کار می‌کند که رادیو و درایور آن اجازه دهند. در 23 دسامبر 2026 یک Raspberry Pi 5 اتصال اینترنت و هات‌اسپات را روی تنها رادیوی داخلی خود و روی یک کانال اجرا کرد، و یک گوشی از هات‌اسپات استفاده کرد.

**در اندازه‌گیری 30 اوت 2026، بالا آوردن هات‌اسپات به قیمت وای‌فای خود دستگاه تمام شد.** درایور `brcmfmac` `iw phy phy0 interface add ap0 type __ap` را رد می کند
با `Input/output error (-5)`، حتی اگر `iw list` تبلیغ می کند
ترکیبی بنابراین دستگاه به تصاحب `wlan0` برمی گردد: آن را آزاد می کند
رابط از NetworkManager، آدرسی را که در شبکه خانه نگه می‌دارد، حذف می‌کند،
و آن را دوباره تایپ می کند. هر دو رد و توالی تصاحب موفق هستند
اندازه گیری و در `PROVENANCE.md` ثبت شد. پانل و گزارش می گویند که چه
هزینه های قبل از وقوع تست: `TestTheTakeoverSaysWhatItCost`. نتیجه 23 دسامبر 2026 با این تفاوت دارد. دلیل آن مشخص نشده است.

ایجاد یک رابط دوم در انتخاب اول باقی می‌ماند، زیرا وقتی کار می‌کند
هیچ هزینه ای برای کاربر ندارد بازگشت مجدد تنها پس از انتخاب اول حاصل می شود
محاکمه شد و رد شد و طرح اول به طور کامل از بین رفت
دوم اعمال می شود.



<!-- SNI upstream credits -->

اعتبارات جعل SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0)، با WinDivert (LGPL-3.0) در Windows x64.
[مجوزهای شخص ثالث، نسخه های منبع، و اعتبار](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه اندازی و پروتکل های پشتیبانی شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای دور زدن DPI: راه اندازی و محدودیت ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>


<!-- English-source-sha256: bfaada8371e7415d0a69c962e94adadd9f0564bafe265491a8619ac509f909db -->
