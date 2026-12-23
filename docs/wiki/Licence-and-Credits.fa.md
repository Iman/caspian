<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur)

</div>

<div dir="rtl" align="right">

<a id="licence-and-credits"></a>
# مجوز و اعتبار



[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این راهنما از README موجود می آید. اندازه گیری های آن تاریخ اصلی خود را حفظ می کند. این حرکت مستندسازی اجرای آزمایشی جدیدی را گزارش نمی‌کند.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="licence"></a>
## مجوز

AGPL-3.0-or-later، با سه عبارت اضافی تحت بخش 7. هر سه عبارت هستند
بخش 7 مهربانی اجازه می دهد و هیچ کدام کاری را که می توانید با نرم افزار انجام دهید محدود نمی کند:
اعلان حق نشر، این انتساب و ارجاع قابل مشاهده به را حفظ کنید
پروژه کاسپین در هر رابط کاربری; اگر نسخه خود را تغییر داده اید علامت بزنید
آن را اصلاح کنید؛ و از نام نویسندگان یا پروژه برای تبلیغات استفاده نکنید،
که شامل درخواست کمک های مالی، حمایت مالی یا کمک های مالی به آن نام ها می شود. را
متن کامل به زبان [`LICENSE`](https://github.com/Iman/caspian/blob/main/LICENSE) و شرایط به زبان [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) است.

عبارت سوم استفاده از NAMES و هیچ چیز دیگری را محدود می کند. شما آزاد می مانید که
اجرای، مطالعه، تغییر و توزیع مجدد نرم افزار تحت AGPL، برای هر کدام
هدف از جمله تجاری کاری که ممکن است انجام ندهید جمع آوری پول در این است
نام نویسندگان

دلیل انتخاب AGPL به جای GPL این است که این برنامه معمولاً به صورت سرویسی اجرا می‌شود که دیگران به آن وصل می‌شوند، و بخش 13 فاصله‌ای را می‌بندد که GPL ساده باز می‌گذارد. مجوز آسان‌گیر هم ممکن نیست، چون فایل اجرایی کد GPL-3.0-or-later را به صورت ایستا پیوند می‌دهد: `github.com/enfein/mieru`, `github.com/metacubex/mihomo`, `github.com/sagernet/sing`، `github.com/sagernet/sing-quic` و `github.com/anytls/sing-anytls`. پس اثر ترکیبی باید با شرایط خانواده GPL باشد و MIT یا Apache-2.0 برای آن در دسترس نیست. روش‌ها و قالب‌های تازه در شاخه main هستند، در v0.2.14 نیستند و با انتشار بعدی می‌آیند.

<a id="built-on"></a>
## ساخته شده بر روی

کاسپین مقدار کمی کد در اطراف کار دیگران است. موتور است
xray-core، و تجزیه کننده اشتراک لینک XTLS است. هیچکدام از پروژه ها این را تایید نمی کنند
یک به آنها اعتبار داده می شود زیرا کار از آن آنهاست.

| پروژه | مجوز | کاری که اینجا انجام می دهد |
|---|---|---|
| [xray-core](https://github.com/xtls/xray-core) | MPL-2.0 | موتور پروکسی، به جای اجرا به عنوان یک برنامه جداگانه، در فرآیند پیوند داده شده است |
| [libXray](https://github.com/XTLS/libXray) | MIT | تجزیه کننده پیوند اشتراکی که تحت `third_party/libxray-share/` عرضه می شود |
| [REALITY](https://github.com/xtls/reality) | MPL-2.0 | حمل و نقل استتار TLS |
| [uTLS](https://github.com/refraction-networking/utls) | BSD-3-Clause | تقلید اثر انگشت TLS |
| [quic-go](https://github.com/apernet/quic-go) | MIT | پشته QUIC Hysteria2 فعال می شود |
| [sing](https://github.com/sagernet/sing), [sing-quic](https://github.com/sagernet/sing-quic), [sing-anytls](https://github.com/anytls/sing-anytls) | GPL-3.0-or-later | TUIC v5 و AnyTLS، و دلیل کپی‌لفت بودن این پروژه |
| [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) | MIT | AmneziaWG |
| [quic-go (sagernet)](https://github.com/SagerNet/quic-go) | MIT | پشته QUIC که TUIC روی آن اجرا می‌شود |
| [mieru](https://github.com/enfein/mieru) | GPL-3.0-or-later | Mieru |
| [mihomo](https://github.com/MetaCubeX/mihomo) | GPL-3.0 | ShadowsocksR |
| [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) | GPL-3.0-or-later | ShadowTLS |
| [vaydns](https://github.com/net2share/vaydns) | CC0-1.0 | DNS (dnstt, VayDNS) |
| [kcp-go](https://github.com/xtaci/kcp-go), [smux](https://github.com/xtaci/smux) | MIT | DNS (dnstt, VayDNS) |
| [juicity](https://github.com/juicity/juicity) v0.5.0, Copyright (c) 2023 juicity | AGPL-3.0 | Juicity |
| [daeuniverse/outbound](https://github.com/daeuniverse/outbound) c607702d1c85, Copyright (c) 2022-2024 daeuniverse Organization | AGPL-3.0 | Juicity |
| [netlink](https://github.com/vishvananda/netlink) | Apache-2.0 | رابط ها، آدرس ها و مسیرها |
| [miekg/dns](https://github.com/miekg/dns) | BSD-3-Clause | مدیریت پیام DNS |
| [gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause | حمل و نقل WebSocket |
| [Wintun](https://www.wintun.net/) | مجوز باینری از پیش ساخته Wintun | درایور تونل امضا شده `wintun.dll` در ویندوز |
| [زمان اجرا دات نت و فرم های ویندوز](https://github.com/dotnet/runtime) | MIT | زمان اجرای برنامه کمکی ویندوز و سینی مستقل |
| `System.ServiceProcess.ServiceController` | MIT | کنترل سرویس ویندوز از `CaspianControl.exe` |

نصب ویندوز شامل `wintun.dll` است. ساخت SNI همچنین شامل WinDivert در ویندوز x64 است.
کاسپین باینری رسمی امضا شده Wintun 0.14.1 را بدون تغییر توزیع می کند.
مجوز آن در است
[`third_party/wintun/PREBUILT-BINARIES-LICENSE.txt`](https://github.com/Iman/caspian/blob/main/third_party/wintun/PREBUILT-BINARIES-LICENSE.txt) و کپی شده است
`C:\Program Files\Caspian\WINTUN-LICENSE.txt` در حین نصب.

`caspian-tethering.exe` و `CaspianControl.exe` دات نت مستقل هستند
برنامه ها اجزای دات نت آنها در داخل فایل های اجرایی هستند نه در کنار آنها
آنها را به عنوان DLL اضافی. مجوز دات نت و اعلامیه ها در `third_party/dotnet/` هستند.
بسته مرجع Windows SDK یک ورودی ساخت است و با آن نصب نمی شود
خزر.

همچنین به `hostapd`، `dnsmasq`، `nftables`، `iw` و `iproute2` روی
دستگاه این برنامه‌ها به‌جای اینکه پیوند داده شوند، به‌عنوان برنامه‌های مجزا اجرا می‌شوند
مجوزها روی این مجوز تأثیری ندارند، اما دستگاه بدون آنها چیزی نیست.

[`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) رکورد کامل را دارد: هر ماژول در باینری، مجوز خوانده می شود
از فایل مجوز خود، و استدلال سازگاری.



<!-- SNI upstream credits -->

اعتبارات جعل SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0)، با WinDivert (LGPL-3.0) در Windows x64.
[مجوزهای شخص ثالث، نسخه های منبع، و اعتبار](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<a id="sni-idea-acknowledgements"></a>
## قدردانی ایده SNI

کاسپین همچنین به نویسندگان و مشارکت‌کنندگان این پروژه‌ها برای ایده‌ها و مقایسه‌های اجرایی که به کار SNI آن کمک می‌کند، اعتبار می‌دهد.
کد و فایل های اجرایی آن ها باندل نیستند.

- [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof): مقایسه ارسال SNI را انجام دهید.
- [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust): اجرای Rust SNI و مقایسه ویژگی.
- [bol-van/zapret](https://github.com/bol-van/zapret): استراتژی‌ها و تشخیص‌های دور زدن DPI.
- [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI): استراتژی های دور زدن DPI.
- [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android): ایده های یکپارچه سازی Android SNI.

کد تطبیقی مجوز و اطلاعیه های بالادستی خود را حفظ می کند.
تصدیق ایده اجازه کپی کد را نمی دهد یا به معنای تایید است.
برای نسخه های بازبینی شده، مجوزها و دامنه استفاده، [اعتبارات شخص ثالث](https://github.com/Iman/caspian/wiki/Third-Party-Credits.fa) را ببینید.

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه اندازی و پروتکل های پشتیبانی شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای دور زدن DPI: راه اندازی و محدودیت ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

[WinDivert - ریحان (ریحان00)](https://github.com/basil00/WinDivert/tree/v2.2.2): Windows x64، LGPL-3.0.

</div>


<!-- English-source-sha256: 7db296f4ff6601bb0bece24d76b6d00102ee5b984048325e16267d9860c056a5 -->
