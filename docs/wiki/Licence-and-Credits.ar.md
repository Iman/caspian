<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur)

</div>

<div dir="rtl" align="right">

<a id="licence-and-credits"></a>
# الترخيص والاعتمادات



[ويكي Caspian](https://github.com/Iman/caspian/wiki/Home.ar)

> يأتي هذا الدليل من ملف README الموجود. تحتفظ قياساتها بتواريخها الأصلية. لا يُبلغ نقل التوثيق هذا عن تشغيل اختباري جديد.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="licence"></a>
## الترخيص

AGPL-3.0-or-later، مع ثلاثة شروط إضافية بموجب القسم 7. الثلاثة جميعها من
يسمح القسم 7 اللطيف ولا شيء يقيد ما يمكنك فعله بالبرنامج:
الحفاظ على إشعار حقوق الطبع والنشر، وهذا الإسناد وإشارة واضحة إلى
مشروع Caspian في أي واجهة مستخدم؛ ضع علامة على الإصدار الخاص بك على أنه تم تغييره إذا كنت
تعديله؛ ولا تستخدم أسماء المؤلفين أو المشروع للدعاية،
والتي تتضمن التماس التبرعات أو الرعاية أو المنح بهذه الأسماء. ال
النص الكامل موجود في [`LICENSE`](https://github.com/Iman/caspian/blob/main/LICENSE) والمصطلحات موجودة في [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE).

يقيد هذا المصطلح الثالث استخدام NAMES ولا شيء آخر. تظل حراً في
تشغيل ودراسة وتعديل وإعادة توزيع البرنامج بموجب AGPL لأي شخص
غرض بما في ذلك غرض تجاري. ما لا يجوز لك فعله هو جمع الأموال في
اسم المؤلفين.

اختيرت AGPL لا GPL لأن هذا البرنامج يُشغَّل عادةً خدمةً يتصل بها آخرون، والقسم 13 يسد الثغرة التي تتركها GPL العادية. ولا يمكن استخدام ترخيص متساهل لأن الملف التنفيذي يربط ربطًا ثابتًا شيفرة GPL-3.0: `github.com/enfein/mieru`, `github.com/metacubex/mihomo`, `github.com/sagernet/sing` و`github.com/sagernet/sing-quic` و`github.com/anytls/sing-anytls`. لذلك يجب أن يكون العمل المدمج بشروط عائلة GPL، ولا تتاح له MIT أو Apache-2.0. الطرق والصيغ الجديدة موجودة في الإصدار v0.3.0.

<a id="built-on"></a>
## بنيت على

Caspian عبارة عن كمية صغيرة من التعليمات البرمجية حول عمل الآخرين. المحرك هو
xray-core، ومحلل ارتباط المشاركة هو XTLS. ولا يؤيد أي من المشروعين هذا
واحد؛ يُنسب إليهم الفضل لأن العمل هو عملهم.

| مشروع | الترخيص | ماذا يفعل هنا |
|---|---|---|
| [xray-core](https://github.com/xtls/xray-core) | MPL-2.0 | محرك الوكيل، مرتبط أثناء العملية بدلاً من تشغيله كبرنامج منفصل |
| [libXray](https://github.com/XTLS/libXray) | MIT | محلل ارتباط المشاركة، المباع تحت `third_party/libxray-share/` |
| [REALITY](https://github.com/xtls/reality) | MPL-2.0 | نقل التمويه TLS |
| [uTLS](https://github.com/refraction-networking/utls) | BSD-3-Clause | تقليد بصمة TLS |
| [quic-go](https://github.com/apernet/quic-go) | MIT | يتم تشغيل مكدس QUIC Hysteria2 |
| [sing](https://github.com/sagernet/sing), [sing-quic](https://github.com/sagernet/sing-quic), [sing-anytls](https://github.com/anytls/sing-anytls) | GPL-3.0-or-later | TUIC v5 وHysteria 1 وAnyTLS، وسبب كون هذا المشروع copyleft |
| [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) | MIT | AmneziaWG |
| [wireguard-go](https://github.com/WireGuard/wireguard-go) | MIT | WireGuard |
| [Go](https://go.dev/) | BSD-3-Clause | بيئة تشغيل Go ومكتبتها القياسية داخل البرنامج |
| [quic-go (sagernet)](https://github.com/SagerNet/quic-go) | MIT | مكدس QUIC الذي يعمل عليه TUIC |
| [mieru](https://github.com/enfein/mieru) | GPL-3.0-or-later | Mieru |
| [mihomo](https://github.com/MetaCubeX/mihomo) | GPL-3.0 | ShadowsocksR |
| [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) | GPL-3.0-or-later | ShadowTLS |
| [vaydns](https://github.com/net2share/vaydns) | CC0-1.0 | DNS (dnstt, VayDNS) |
| [kcp-go](https://github.com/xtaci/kcp-go), [smux](https://github.com/xtaci/smux) | MIT | DNS (dnstt, VayDNS) |
| [juicity](https://github.com/juicity/juicity) v0.5.0, Copyright (c) 2023 juicity | AGPL-3.0 | Juicity |
| [daeuniverse/outbound](https://github.com/daeuniverse/outbound) c607702d1c85, Copyright (c) 2022-2024 daeuniverse Organization | AGPL-3.0 | Juicity |
| [netlink](https://github.com/vishvananda/netlink) | Apache-2.0 | الواجهات والعناوين والطرق |
| [miekg/dns](https://github.com/miekg/dns) | BSD-3-Clause | التعامل مع رسائل DNS |
| [gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause | النقل WebSocket |
| [Wintun](https://www.wintun.net/) | ترخيص Wintun للثنائيات المُصممة مسبقًا | برنامج تشغيل النفق `wintun.dll` الموقع على نظام التشغيل Windows |
| [وقت تشغيل .NET ونماذج Windows](https://github.com/dotnet/runtime) | MIT؛ بعض الملفات .NET Library License | مساعد Windows المستقل ووقت تشغيل تطبيق الدرج |
| `System.ServiceProcess.ServiceController` | MIT | التحكم في خدمة Windows من `CaspianControl.exe` |

يتضمن تثبيت Windows `wintun.dll`. يتضمن إصدار SNI أيضًا WinDivert على نظام التشغيل Windows x64.
يقوم Caspian بتوزيع Wintun 0.14.1 الثنائي الرسمي الموقع دون تغييرات.
ترخيصها في
[`third_party/wintun/PREBUILT-BINARIES-LICENSE.txt`](https://github.com/Iman/caspian/blob/main/third_party/wintun/PREBUILT-BINARIES-LICENSE.txt) ويتم نسخه إلى
`C:\Program Files\Caspian\WINTUN-LICENSE.txt` أثناء التثبيت.

`caspian-tethering.exe` و`CaspianControl.exe` هما .NET مستقلان بذاتهما
البرامج. مكونات .NET الخاصة بهم موجودة داخل الملفات القابلة للتنفيذ، وليس بجانبها
لهم كمكتبات DLL إضافية. ترخيص .NET والإشعارات موجودة في `third_party/dotnet/`.
يُثبَّت البرنامج المساعد لـ Mobile Hotspot، وهو `caspian-tethering.exe`، مع Caspian ويحتوي على `Microsoft.Windows.SDK.NET.dll` و`WinRT.Runtime.dll` من إسقاط Windows SDK. تسمح شروط Microsoft لهذه الملفات بإعادة توزيعها كجزء من برنامج.

توجد نصوص التراخيص الكاملة في `THIRD-PARTY-LICENSES.txt`. يثبّته Windows مع `LICENSE.txt` و`NOTICE.txt` في `C:\Program Files\Caspian`. تحتوي صورة قرص macOS على الملفات الثلاثة نفسها، ويحتفظ بها `Caspian.app` في `Contents/Resources`. على Linux يكتب المثبّت `LICENSE` و`NOTICE` و`THIRD-PARTY-LICENSES.txt` في `/usr/local/share/doc/caspian/`، ويطبع الأمر `caspian licenses` هذه النصوص.

شيفرة Juicity المقتبسة من مشاريع أخرى، في `internal/outbound/juicity/juicity.go`، مرخّصة بموجب AGPL-3.0-only. وللبرنامج المساعد لنقطة الاتصال `caspian-tethering` إذن إضافي بموجب القسم 7 من AGPL يخص `Microsoft.Windows.SDK.NET.dll` و`WinRT.Runtime.dll`، ويبقى هذان الملفان خاضعين لشروط Microsoft.

كما أنها تحتاج إلى `hostapd` و`dnsmasq` و`nftables` و`iw` و`iproute2` على
آلة. يتم تشغيل هذه البرامج كبرامج منفصلة بدلاً من ربطها ببعضها البعض
التراخيص لا تؤثر على هذا، ولكن الجهاز لا شيء بدونها.

[`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) يحمل السجل الكامل: كل وحدة في الثنائي، قراءة الترخيص
من ملف الترخيص الخاص به، وأسباب التوافق.



<!-- SNI upstream credits -->

أرصدة انتحال SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0)، مع WinDivert (LGPL-3.0) على نظام التشغيل Windows x64.
[تراخيص الطرف الثالث، والإصدارات المصدر، والائتمانات](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<a id="sni-idea-acknowledgements"></a>
## اعترافات فكرة SNI

ينسب Caspian أيضًا الفضل إلى مؤلفي هذه المشاريع والمساهمين فيها للأفكار ومقارنات التنفيذ التي استرشد بها عمل SNI.
لا يتم تجميع التعليمات البرمجية والملفات التنفيذية الخاصة بهم.

- [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof): مقارنة إعادة توجيه Go SNI.
- [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust): تنفيذ Rust SNI ومقارنة الميزات.
- [bol-van/zapret](https://github.com/bol-van/zapret): استراتيجيات وتشخيصات التحايل على DPI.
- [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI): استراتيجيات التحايل على DPI.
- [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android): أفكار تكامل Android SNI.

يحتفظ الكود المعدل بترخيصه وإشعاراته الأولية.
لا تمنح إقرارات الفكرة الإذن بنسخ التعليمات البرمجية أو تشير ضمنيًا إلى التأييد.
راجع [اعتمادات طرف ثالث](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ar) للاطلاع على الإصدارات والتراخيص ونطاق الاستخدام الذي تمت مراجعته.

<!-- Caspian guide navigation -->

أدلة Caspian: [الإعداد والبروتوكولات المدعومة](https://github.com/Iman/caspian/wiki/Home.ar) · [انتحال SNI للتحايل على DPI: الإعداد والحدود](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ar).

[WinDivert، باسل (basil00)](https://github.com/basil00/WinDivert/tree/v2.2.2): نظام التشغيل Windows x64، LGPL-3.0.

</div>


<!-- English-source-sha256: e0b8888795b2f111168e7ff666d10a0a8e852355f6c8df8d114344aa753f2f75 -->
