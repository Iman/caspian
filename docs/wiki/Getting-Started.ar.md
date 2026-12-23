<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur)

</div>

<div dir="rtl" align="right">

<a id="getting-started"></a>
# البدء



[للتعرف على مخططات الاتصال وإعداد الكابل أولاً وإعادة تشغيل الخدمة والأخطاء الشائعة، اقرأ دليل استكشاف الأخطاء وإصلاحها للمستخدم المنزلي.](https://github.com/Iman/caspian/wiki/Troubleshooting.ar)

[ويكي قزوين](https://github.com/Iman/caspian/wiki/Home.ar)

> يأتي هذا الدليل من ملف README الموجود. تحتفظ قياساتها بتواريخها الأصلية. لا يُبلغ نقل التوثيق هذا عن تشغيل اختباري جديد.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-it-is-for"></a>
## ما هو عليه

الجمهور هو شخص تم إعطاؤه تكوينًا عمليًا من قبل شخص يثق به،
ومن يريد أن تعمل الأجهزة الموجودة في الغرفة. لن يفتحوا محطة ،
قراءة سجل، أو تحرير ملف. بعد التثبيت، يحدث كل إجراء في الملف
لوحة. راجع [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md)، الأقسام 5.1 و5.2.

المحرك هو xray-core v26.11.9 (إصدار وحدة Go `v1.260327.1-0.20261109052709-676eaf66f8f0`)، مرتبط بالثنائي بدلاً من
تم تنزيله. محلل ارتباط المشاركة هو حزمة MIT `share` من XTLS/libXray،
يتم بيعها في العلامة v26.3.27 تحت `third_party/libxray-share/` بترخيصها الخاص
أبقى بجانبه.

يقبل `supportedSchemes` في [`internal/link/link.go`](https://github.com/Iman/caspian/blob/main/internal/link/link.go) ستة عشر مخططًا: `vless`، بما في ذلك REALITY، بالإضافة إلى `vmess` و`trojan` و`ss` و`socks` و`hysteria2` و`hy2` و`naive+https`, `mierus`, `mieru`, `juicity`, `hysteria`, `ssr`, `tuic` و`anytls` و`wireguard`. أي شيء آخر، بما في ذلك `snell`، يُرفض بالاسم. ملفات `.conf` الخاصة بـ WireGuard وAmneziaWG وsing-box JSON وSIP008 تُلصق في المربع نفسه.

الطرق والصيغ الجديدة موجودة في الفرع main وليست في v0.2.14، وستأتي مع الإصدار القادم.

يمكن أيضًا لصق ثماني طرق أخرى وتشغيلها: NaiveProxy وShadowTLS وMieru وJuicity وHysteria 1 وShadowsocksR وTor مع الجسور ونفق DNS. لم يثبت عملها إلا على loopback، لا على عتاد ولا على نقطة اتصال حقيقية ولا مع مزود حقيقي. عليك تثبيت Tor بنفسك؛ فـ Caspian لا يتضمنه ولا ينزّله. لا تحمل ShadowTLS وNaiveProxy ونفق DNS وTor حركة UDP. يحتاج Mieru إلى ساعة صحيحة. لا يوفّر ShadowsocksR حماية حديثة، وشيفرته `none` لا تشفّر شيئًا. NaiveProxy هنا ليس Chromium وتمييزه أسهل. يقطع `juicity-server` حزم UDP عند 2048 بايتًا.

يعمل أيضًا الإعداد غير المشفَّر: VLESS إلى خادم عام بلا TLS ولا REALITY ولا VLESS Encryption، وSOCKS إلى خادم عام، وShadowsocksR بالشيفرة `none`. وتحذّر اللوحة من أن مزود الإنترنت يستطيع رؤية أسماء المواقع التي تزورها وعناوينها، ونسخ بيانات الدخول الموجودة في الإعداد، وقراءة أي صفحة ليست HTTPS. اطلب إعدادًا فيه TLS أو REALITY. ويُرفض تزييف SNI وتقسيم TLS مع مثل هذا الإعداد.

<a id="what-it-needs"></a>
## ما يحتاجه

يحتاج الاتصال إلى Windows 10 الإصدار 2004 (النسخة 19041) أو إصدار أحدث. على أقدم
Windows، العودة إلى الإصدار 1607، يتم تثبيت Caspian وتفتح اللوحة وتقول
ما لا يستطيع هذا الإصدار فعله. تتضمن الإصدارات الحالية Windows 10 الإصدار 2004 (النسخة 19041) أو الإصدارات الأحدث و
Windows 11 على x64 وARM64، وmacOS 13 أو أحدث على Intel وApple Silicon، و
Linux على x86_64 وARM64 وARMv7 وARMv6. أندرويد و iOS
ليسوا مضيفين للبوابة؛ تنضم الهواتف والأجهزة اللوحية إلى شبكة Caspian Wi-Fi كعملاء.

يسجل [`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md) الجهاز الذي كان عليه
تم تطويره وقياسه وفقًا لـ: Raspberry Pi 5 Model B Rev 1.0 وDebian 13
(تريكسي)، النواة 6.18.34+rpt-rpi-2712 aarch64، nftables 1.1.3، iw 6.9،
iproute2 6.15.0، brcmfmac على phy0، تم تقديم NetworkManager بواسطة netplan.

[`install.sh`](https://github.com/Iman/caspian/blob/main/install.sh) يرفض، قبل أن يلمس الجهاز، أي شيء ليس من نظام Linux
على x86_64، أو aarch64، أوarmv7l، أوarmv6l، مع الإصدار systemd 240 أو الأحدث، قم بتشغيله كجذر.
كل رفض يذكر ما وجده.

تحتاج الواجهة الخلفية لنظامي Linux وRaspberry Pi إلى واجهتين للشبكة في إحدى هاتين الواجهتين
الترتيبات أدناه. راجع [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md)، القسم 4.7. الحالي
تستخدم الواجهة الخلفية لنظام التشغيل macOS شبكة إيثرنت سلكية للاتصال بالإنترنت ومدمجة
واي فاي لنقطة الاتصال. يستخدم Windows محول Wi-Fi يدعم الهاتف المحمول
نقطة اتصال.

```mermaid
flowchart LR
    subgraph modea["Mode A, the measured one"]
        A1["Ethernet<br/>brings the internet in"] --- A2["Built-in WiFi<br/>becomes the hotspot"]
    end
    subgraph modeb["Mode B, never run on real hardware"]
        B1["Built-in WiFi<br/>brings the internet in"] --- B2["USB adapter reporting AP support<br/>becomes the hotspot"]
    end
```

لم يتم تشغيل الوضع B مطلقًا. يسجل `PROVENANCE.md` أن الهدف قد تم تحديده بالضبط
راديو واحد ولا يوجد جهاز USB متصل، لذلك يتم توصيل كل وضع B في الشجرة
تأليف بدلا من التقاطها.

**بالنسبة للأجهزة التي تم قياسها، فإن رفع نقطة الاتصال يكلف الصندوق نفسه
WiFi.** يرفض برنامج التشغيل `brcmfmac` `iw phy phy0 interface add ap0 type __ap`
مع `Input/output error (-5)`، على الرغم من أن `iw list` يعلن عن
مزيج. لذلك يعود الجهاز إلى الاستيلاء على `wlan0`: فهو يطلق ملف
واجهة من NetworkManager، تزيل العنوان الموجود على الشبكة المنزلية،
ويعيد كتابته. كل من الرفض وتسلسل الاستحواذ الناجح
تم قياسها وتسجيلها في `PROVENANCE.md`. اللوحة والسجل يقولان ما ذلك
التكاليف قبل حدوثها. الاختبار: `TestTheTakeoverSaysWhatItCost`.

يبقى إنشاء واجهة ثانية هو الخيار الأول، لأنه عندما يتم تشغيله
لا يكلف المستخدم شيئا. يتم الوصول إلى الخيار الاحتياطي فقط بعد الاختيار الأول
تمت محاكمتها ورفضها، وتم هدم الخطة الأولى بالكامل قبل
يتم تطبيق الثاني.



<!-- SNI upstream credits -->

أرصدة انتحال SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0)، مع WinDivert (LGPL-3.0) على نظام التشغيل Windows x64.
[تراخيص الطرف الثالث، والإصدارات المصدر، والائتمانات](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<!-- Caspian guide navigation -->

أدلة Caspian: [الإعداد والبروتوكولات المدعومة](https://github.com/Iman/caspian/wiki/Home.ar) · [انتحال SNI للتحايل على DPI: الإعداد والحدود](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ar).

</div>


<!-- English-source-sha256: 72a3587e0f911df841df2216d3c5e1435738221c6d3be4f035317e1bf1943098 -->
