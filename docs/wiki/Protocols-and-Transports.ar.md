<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur)

</div>

<div dir="rtl" align="right">

<a id="protocols-and-transports"></a>
# البروتوكولات ووسائل النقل



[ويكي Caspian](https://github.com/Iman/caspian/wiki/Home.ar)

> يأتي هذا الدليل من ملف README الموجود. تحتفظ قياساتها بتواريخها الأصلية. لا يُبلغ نقل التوثيق هذا عن تشغيل اختباري جديد.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-you-can-paste-and-what-it-will-refuse"></a>
## ما يمكنك لصقه وما سوف يرفضه

قمت بإحضار التكوين. وهذا ما يقبله الصندوق، مأخوذ من الكود الذي
يقوم بالقبول وليس من قائمة الرغبات. تم قياس كل صف مقابل
`internal/link` والمحرك المثبت.

|  | إنه يعمل | تم رفضه |
|---|---|---|
| مشاركة الروابط | `vless://` `vmess://` `ss://` `socks://` `trojan://` `hysteria2://` `hy2://` `tuic://` `anytls://` `wireguard://` `naive+https://` `mierus://` `mieru://` `juicity://` `hysteria://` `ssr://` | `naive+quic://` `snell://` `ssh://` |
| المستندات الملصقة | Clash and Clash.Meta YAML، إعداد xray JSON كامل أو مصفوفة JSON منها (إعداد "Custom" من v2rayN أو v2rayNG، أو اشتراك BPB يُقدَّم لـ xray)، قائمة الروابط واحدة لكل سطر، اشتراك base64 blob, sing-box JSON, SIP008, WireGuard / AmneziaWG `.conf` | عنوان URL للاشتراك، ومستند Clash مغلف بقاعدة 64، وإعداد xray JSON يتصل الوكيل فيه عبر outbound آخر، ونص يكون سطره الأول عبارة عن تعليق |
| وسائل النقل | `raw` (مكتوب أيضًا `tcp`)، `ws`، `grpc`، `httpupgrade`، `xhttp` (أيضًا `splithttp`)، `kcp` و `mkcp` | `h2`، `h3`، `http`، `quic`، `gun` |
| الأمن | `none`، `tls`، `reality` | `xtls` (النوع القديم)، `allowInsecure` |
| تدفق دون المستوى | `xtls-rprx-vision` أو `xtls-rprx-vision-udp443` أو لا شيء | كل قيمة أخرى |

`h2` و`h3` في هذا العمود المرفوض هما أسماء نقل. HTTP/2 وHTTP/3
يتم حمل أنفسهم: `type=xhttp` مع `security=tls`، وTLS ALPN
يقرر الذي. راجع [يتم تنفيذ HTTP/2 وHTTP/3 تحت عنوان مختلف
الاسم](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar#http2-and-http3-are-carried-under-a-different-name).

ستة أشياء تفاجئ الناس، لذا فهي هنا وليس في الحاشية:

كل عنصر في القائمة متاح. الصق أربعين خادمًا فتعرضها اللوحة كلها لتختار واحدًا؛ ويُستخدم الأول إلى أن تختار. `ss://` و`socks://` إلى نموذج base64 معلومات المستخدم الخاصة بهم، والتهجئة البسيطة `method:password@host` هي رفض. يعمل REALITY على `raw` و`xhttp` و`grpc` فقط، لذلك يتم إقرانه مع يتم رفض WebSocket بواسطة المحرك في وقت اللصق بدلاً من الفشل لاحقًا. `security=` يجب أن يكون صغيرًا هنا على الرغم من أن المحرك نفسه ليس كذلك الرعاية، ويتم إبلاغك بالحرف الكبير `TLS` كـ `none`. `plugin=` يتم تجاهل المعلمة الموجودة على رابط `ss://` دون ذكر ذلك. والاشتراك تم رفض عنوان URL الذي تم لصقه في مربع التكوين، لأن هذا المربع يأخذ التكوينات: the يتم إدخال العنوان في حقل الاشتراك بجانبه، ويقوم Caspian بجلبه فقط عند الضغط على الزر، من خلال النفق.

يُقرأ إعداد xray JSON الكامل من أجل الوكيل فقط ولا شيء غيره. كل كائن هو إدخال واحد في
القائمة، ويُسمّى بحقل remarks الخاص به. من كل كائن يؤخذ الـ outbound الموسوم proxy، وإلا
فأول outbound ببروتوكول وكيل؛ وتُحفظ إعدادات stream الخاصة به كما كُتبت، بما في ذلك finalmask
وخيارات المقبس وترويسة HTTP لـ TCP وبصمة TLS وALPN واسم الخادم. أما inbounds والتوجيه وDNS
وpolicy وبقية outbounds في الإعداد فيتم تجاهلها، لأن الصندوق يقررها بنفسه. الإعداد الذي لا
يحتوي على خادم وكيل، مثل إدخال BPB يكون وكيله outbound من نوع freedom، يُرفض. وكذلك يُرفض
الوكيل المتسلسل عبر outbound آخر باستخدام dialer proxy أو proxy settings: ضع الجزء (fragment)
في finalmask الخاص بالوكيل نفسه بدلًا من ذلك، وهكذا يكتبه BPB أصلًا.

الصورة الكاملة، بما في ذلك أي منها يحمل بايتات حقيقية وأي منها
تم إثبات وجود نهاية إلى نهاية على الأجهزة مع التقاط عنوان الخروج، وهو موجود أدناه
[البروتوكولات ووسائل النقل](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar#protocols-and-transports). تلك ثلاثة مختلفة
المطالبات وهذا المشروع لا يسمح لهم طمس.

<a id="protocols-and-transports-1"></a>
## طرق وصيغ جديدة

الطرق والصيغ الجديدة موجودة في الإصدار v0.3.0.

يمكن لصق WireGuard وAmneziaWG وTUIC v5 وAnyTLS وتشغيلها، وكذلك sing-box JSON وSIP008. وقد يحتوي ملف Clash أيضًا على وكلاء `wireguard` و`tuic` و`anytls`. في القائمة، تُرقَّم روابط الأنواع الجديدة بعد الأنواع القديمة، فيبقى الاختيار المحفوظ على الخادم نفسه.

الطرق الأربع تنقل TCP وUDP. اختبارات آلية في `test/tunnel` ترسل الحركة عبر خوادم مبنية من المكتبات العامة. أي إعداد يغيّر طريقة الاتصال أو وجهته ولا يستطيع الجهاز تنفيذه يُرفض ولا يُحذف بصمت.

### WireGuard

الصق ملف WireGuard بصيغة `.conf`، أو رابط `wireguard://`، أو endpoint من نوع `wireguard` في sing-box، أو وكيل `wireguard` في Clash.

```
[Interface]
PrivateKey = CLIENT_PRIVATE_KEY
Address = 10.66.0.2/32

[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0
Endpoint = 192.0.2.1:51820
```

يُرفض: أكثر من peer واحد؛ و`AllowedIPs` من دون `0.0.0.0/0`؛ ومفتاح مفقود أو خاطئ؛ و`PostUp` و`Table` و`FwMark` وأي سطر آخر ينفّذ أوامر أو يغيّر التوجيه. يُتجاهل سطر `DNS` لأن الجهاز هو من يقرر DNS. الاتصال بالخادم عبر UDP، لذا فإن الشبكة التي تحجب UDP تحجبه.

### AmneziaWG

الصق ملف `.conf` مع أسطر AmneziaWG. يقرأ الجهاز `Jc` و`Jmin` و`Jmax` و`S1` و`S2` ومن `H1` إلى `H4` ومن `I1` إلى `I5` ومن `J1` إلى `J3` و`Itime`.

```
[Interface]
PrivateKey = CLIENT_PRIVATE_KEY
Address = 10.66.0.2/32
Jc = 4
Jmin = 40
Jmax = 70
S1 = 15
S2 = 25
H1 = 1111
H2 = 2222
H3 = 3333
H4 = 4444

[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0
Endpoint = 192.0.2.1:51820
```

يُرفض: `S3` و`S4` ونطاقات الترويسة، وهي إعدادات أحدث، وكل ما يُرفض في WireGuard. الاتصال بالخادم عبر UDP.

### TUIC v5

الصق رابط `tuic://`، أو outbound من نوع `tuic` في sing-box، أو وكيل `tuic` في Clash.

```
tuic://11111111-2222-4333-8444-555555555555:PASSWORD@192.0.2.1:443?alpn=h3&congestion_control=bbr&sni=example.com
```

المعاملات التي تُقرأ من الرابط هي `congestion_control` و`udp_relay_mode` و`alpn` و`sni` و`allow_insecure` و`pcs`. كل ما عداها يُرفض، وكذلك `disable_sni` و`token` من الإصدار 4. يُتحقق من الشهادة، ويرفض المحرك `allow_insecure=1`. الاتصال بالخادم عبر UDP.

### AnyTLS

الصق رابط `anytls://`، أو outbound من نوع `anytls` في sing-box، أو وكيل `anytls` في Clash.

```
anytls://PASSWORD@192.0.2.1:443/?sni=example.com
```

المعاملات التي تُقرأ من الرابط هي `sni` و`insecure` و`alpn` و`fp` و`pcs`. يلزم TLS فوق TCP، ويرفض المحرك `insecure=1`. الاتصال بالخادم عبر TCP. ينتقل UDP داخل هذا الاتصال، لذا يجب أن يدعم الخادم UDP فوق TCP الإصدار 2.

### sing-box JSON وSIP008

من مستند sing-box تؤخذ الخوادم فقط: outbounds وendpoints الخاصة بـ WireGuard. يُتجاهل توجيهه وDNS ومجموعاته. يُرفض `detour` أو تعدد الإرسال أو شهادة العميل أو التمويه غير المعروف. من مستند SIP008 يؤخذ كل خادم، ويُرفض الخادم الذي يحتاج إلى إضافة.

```json
{"outbounds":[{"type":"tuic","server":"192.0.2.1","server_port":443,
  "uuid":"11111111-2222-4333-8444-555555555555","password":"PASSWORD",
  "tls":{"enabled":true,"server_name":"example.com"}}]}
```

```json
{"version":1,"servers":[{"server":"192.0.2.1","server_port":8388,
  "method":"aes-256-gcm","password":"PASSWORD"}]}
```

### القيود

تزوير SNI لا ينطبق على أي من هذه الطرق. تتحقق اللوحة من رد الخادم بفتح اتصال TCP. ولا تفعل ذلك مع خادم يُوصل إليه عبر UDP (WireGuard وAmneziaWG وTUIC v5 وJuicity وHysteria 1 وHysteria2 وMieru عبر UDP)، ولا مع نفق DNS أو Tor. لذلك لا يُبلَّغ عند التشغيل عن خادم من هذا النوع إذا كان متوقفًا.

### ثماني طرق أخرى

يمكن أيضًا لصق ثماني طرق أخرى وتشغيلها: NaiveProxy وShadowTLS وMieru وJuicity وHysteria 1 وShadowsocksR وTor مع الجسور ونفق DNS. حالة اختبارها في [حالة الاختبار](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar#test-status).

| الطريقة | ما الذي يُلصق |
|---|---|
| NaiveProxy | رابط `naive+https://`، أو ملف `config.json` الخاص بـ naiveproxy، أو sing-box من نوع `naive` |
| ShadowTLS | sing-box من نوع `shadowsocks` مع `detour` إلى `shadowtls`، أو Clash من نوع `ss` مع `shadow-tls` |
| Mieru | رابط `mierus://` أو `mieru://`، أو Clash من نوع `mieru` |
| Juicity | رابط `juicity://` |
| Hysteria 1 | رابط `hysteria://`، أو إعداد العميل بصيغة JSON، أو Clash أو sing-box من نوع `hysteria` |
| ShadowsocksR | رابط `ssr://` أو Clash من نوع `ssr` |
| Tor | أسطر الجسور، جسر في كل سطر: `obfs4` أو `webtunnel` أو `meek_lite` أو عادي. عدة أسطر تُعد عنصرًا واحدًا |
| نفق DNS | كائن JSON معروض أدناه |

ليس لنفق DNS رابط مشاركة قياسي لا في dnstt ولا في VayDNS، لذلك يقبل Caspian كائن JSON خاصًا به. قيمة `transport` هي `udp` أو `dot` أو `doh`. ويكون `resolver` بصيغة `host:port`، أو عنوان `https` مع `doh`. أما `username` و`password` فاختياريان ويخصان وكيل SOCKS5 خلف خادم النفق. وتختار `vaydns` بالقيمة `true` صيغة VayDNS. ويوجّه الجهاز المحلّل خارج النفق.

```json
{"dnstunnel":{"domain":"t.example.com","publicKey":"SERVER_PUBLIC_KEY_64_HEX",
  "transport":"doh","resolver":"https://doh.example.com/dns-query"}}
```

عليك تثبيت Tor بنفسك؛ فـ Caspian لا يتضمنه ولا ينزّله. لا تحمل ShadowTLS وNaiveProxy ونفق DNS وTor حركة UDP. يحتاج Mieru إلى ساعة صحيحة. لا يوفّر ShadowsocksR حماية حديثة، وشيفرته `none` لا تشفّر شيئًا. NaiveProxy هنا ليس Chromium وتمييزه أسهل. يقطع `juicity-server` حزم UDP عند 2048 بايتًا.

مع ShadowTLS وNaiveProxy ونفق DNS وTor تُسقَط حركة UDP القادمة من أجهزتك ولا تُرسل مباشرة أبدًا. ويظل البحث عن الأسماء يعمل لأن الجهاز يسأل محلّلاته عبر TCP من خلال الوكيل. إذا كان UDP معطلًا في خادم Hysteria 1 أو ShadowsocksR يتعطل البحث عن الأسماء، لأن الجهاز يسأل محلّلاته عبر UDP مع هاتين الطريقتين.

يُرفض: `faketcp` و`wechat-video` في Hysteria 1؛ وجسور `snowflake` وأي سطر جسر فيه `proxy=` أو `targets=`؛ وShadowTLS الإصدار 1؛ وأي إعداد يعطّل التحقق من الشهادة.

ثبّت Tor قبل التشغيل: `apt install tor obfs4proxy` على Debian وUbuntu وRaspberry Pi OS (من مستودع Tor Project)، و`dnf install tor obfs4` على Fedora، و`brew install tor obfs4proxy` أو `sudo port install tor` على macOS، وعلى Windows فك Tor Expert Bundle في `C:\Program Files\Tor`. لا يوجد `obfs4proxy` في MacPorts، فلا تعمل هناك إلا الجسور العادية. وتحتاج جسور `webtunnel` إلى `lyrebird`. وإذا نقص شيء تعرض اللوحة الخطوات. قد يستغرق بدء Tor حتى ثلاث دقائق.

<a id="test-status"></a>
## حالة الاختبار

الحالة في 23 ديسمبر 2026.

- نجحت كل الطرق الجديدة، ما عدا نفق DNS، في اختبار مع خادم حقيقي واحد على الإنترنت، من Linux، مع إيقاف جهاز النفق. نجحت في حركة الويب، وفي UDP حيث تنقله الطريقة.
- اختُبر Tor بجسر `obfs4` فقط.
- استخدم هاتف نقطة الاتصال على Windows 11 مع VLESS REALITY ومع TUIC.
- استخدم هاتف نقطة الاتصال على Raspberry Pi 5 مع VLESS REALITY، مع الإنترنت ونقطة الاتصال على Wi-Fi المدمج بتردد 2.4 غيغاهرتز.

لم يُختبر:

- نفق DNS على خادم حقيقي.
- الطرق الجديدة الأخرى عبر نقطة اتصال.
- مزود تجاري.
- جسور `webtunnel` و`meek_lite`.
- السرعة.
- Caspian على حاسوب يشغّل Docker أيضًا.
- نقطة اتصال macOS بهذا الإصدار.

على Windows، إذا انهارت خدمة Caspian، تتوقف نقطة الاتصال ويعود الحاسوب إلى استخدام اتصاله بالإنترنت.

## البروتوكولات ووسائل النقل

يحمل رابط المشاركة ثلاثة أشياء منفصلة، ويساعد على الفصل بينها:
بروتوكول الوكيل، والنقل الذي يحمله، وطبقة التشفير المغلفة
حول هذا النقل. رابط VLESS عبر WebSocket مع TLS ورابط VLESS
عبر TCP العادي مع REALITY هما نفس البروتوكول الذي يصل إلى نفس النوع
الخادم بطريقتين مختلفتين. لقد فشلوا بطرق مختلفة.

بروتوكولات الوكيل هي المخططات المذكورة أعلاه. VLESS هو الأكثر من ذلك
تستخدم أمثلة هذا المستند، لأنه تم تصميم REALITY من أجله. لا شيء
في الجهاز خاص به. المحلل اللغوي ينتج وصفا،
يقوم `internal/xcfg` بتكوين مستند المحرك حوله وبقية الصندوق
لا يعرف البروتوكول الذي يحمله.

تأتي عمليات النقل من xray-core ويتم تسميتها في المحلل اللغوي المباع:

- `tcp`، مكتوب أيضًا `raw`
- `ws`، لـ WebSocket
- `httpupgrade`
- `xhttp`، البروتوكول الذي كان يسمى سابقًا SplitHTTP. كلا التهجئة تحليل
- `grpc`
- `kcp` و`mkcp`، لـ mKCP

`h2`، `http`، `h3` و`quic` ليسوا في تلك القائمة. نسخة المحرك هذه الدبابيس
إزالتها، لذلك يتم رفض الارتباط الذي يطلب واحدًا بدلاً من حمله، و
`TestRemovedTransportsAreRefusedWithASentence` في `internal/link` يحمل ذلك
الرفض في مكانه

تعتمد مدى جودة قراءة الرفض على المسار الوارد. وثيقة Clash تسمي واحدًا
يحصل على جملة حول النقل. نفس النقل في معلمة `type=`
على رابط المشاركة يصل كرسالة عامة "لم يكن هناك شيء في النص الملصق وكيلاً
الرابط يفهمه هذا المربع"، وهو صحيح وغير مفيد.
`TestRemovedTransportInAURIIsReportedLessWell` يثبت هذا الاختلاف لذا فهو
الفجوة المعروفة بدلا من المفاجأة.

<a id="http2-and-http3-are-carried-under-a-different-name"></a>
### يتم تنفيذ HTTP/2 وHTTP/3 تحت اسم مختلف

لا يعني رفض `type=h2` أو `type=quic` أن الصندوق لا يمكنه التحدث بهما.
وهذا يعني أن الإملاء انتقل. استبدل XHTTP كليهما، ويختار HTTP الخاص به
الإصدار من TLS ALPN بدلاً من اسم النقل:

| ماذا تريد | ماذا أكتب |
|---|---|
| HTTP/3، وهو QUIC | `type=xhttp` مع `security=tls`، `alpn=h3` و`mode=stream-one` |
| HTTP/2 | `type=xhttp` مع `security=tls` وأي ALPN ليس `h3` بالضبط |
| سريع، دون XHTTP | رابط `hysteria2://`، وهو رابط QUIC بالأسفل ويحتاج إلى `alpn=h3` |

تصل المفاتيح إلى المحرك دون أن يمسها أحد: `internal/xcfg` يحمل الصادر كـ
JSON غير شفاف ولا يقوم بفك ترميزه مطلقًا، لذلك `alpn` و`mode` و`xmux` وضبط QUIC
تصل الكتلة تمامًا كما تم لصقها.

أربعة تفاصيل تحدد ما إذا كنت ستحصل على h3 أو ستحصل على شيء آخر بصمت:

يجب أن تكون `alpn` قيمة واحدة بالضبط ويجب أن تكون تلك القيمة `h3`. الكتابة
يمنحك `alpn=h3,h2` HTTP/2 بدون تحذير، لأن المحرك يأخذ قائمة
بأي طول آخر كطلب للإصدار 2. REALITY يفرض HTTP/2 كلما
إنه موجود، لذا فإن REALITY وh3 متنافيان ويتم الاقتران بينهما
كنت H2 بدلا من خطأ. يجب تعيين `mode` بشكل صريح، لأن
يتم الحل الافتراضي إلى `packet-up` بدلاً من شكل `stream-one` للمحرك
أسماء كبديل QUIC. و`downloadSettings` للتحميل المقسم و
تم رفض التنزيل مع `mode: stream-one`؛ يحتاج هذا المزيج
`stream-up`.

هناك تصادم واحد في المفردات يستحق ذكره بوضوح، لأنه يقرأ مثل
التناقض: تم رفض `type=h3`، ومطلوب `alpn=h3`. هم
مجالات مختلفة. الأسماء الأولى لوسيلة نقل لم تعد موجودة؛ الثاني
أسماء البروتوكول الذي تم التفاوض عليه داخل TLS.

يتم قبول هذه التكوينات والتحقق من صحتها بواسطة الصندوق. لم يفعلوا ذلك بعد
تم دفعه ضد خادم مباشر من هنا، لذا تعامل مع الصف باعتباره صف المحرك
القدرة وليس كشيء شاهده هذا المشروع العمل.

طبقة الأمان هي `reality` أو `tls` أو `none`.

ليست كل مجموعة مفيدة بنفس القدر. عادةً ما يتم إقران REALITY مع عادي
TCP، لأن طريقته بأكملها هي استعارة مصافحة TLS لموقع حقيقي، لذلك
إن تغليفها بطبقة TLS أخرى يهزم هذه النقطة. WebSocket وHTTPUpgrade و
يوجد XHTTP ليبدو مثل حركة مرور الويب العادية لشيء يقوم بفحص ملف
اتصال، وعادة ما يتم إقرانها مع TLS لنفس السبب العادي
الموقع هو. WebSocket مع `security=none` هو الشكل الوحيد الذي يجب التفكير فيه مرتين
حول. إنه نص عادي على السلك، ولا يكون معقولًا إلا عندما يكون هناك شيء آخر
يوفر بالفعل التشفير، مثل CDN الذي ينهي TLS أمام
الخادم.

<a id="three-different-claims-kept-apart"></a>
### ثلاث مطالبات مختلفة، متباعدة

التمييز أدناه هو أهم شيء في هذه الوثيقة. اقرأ
عناوين الأعمدة قبل الصفوف.

| المطالبة | ما يرتكز عليه | ما يستحق |
|---|---|---|
| المحلل يقبل ذلك | `internal/link`، ووثيقة المحرك الذهبي المخصصة | الوثيقة مستقرة. لم يتم الاتصال بأي شيء |
| يحمل بايت | `test/tunnel`، خادم حقيقي للأشعة السينية على الاسترجاع | انتقلت حركة المرور من خلال البروتوكول. لا يوجد مخرج IP ولا جهاز ولا إنترنت |
| لقد ثبت من النهاية إلى النهاية | `test/hardware`، هاتف حقيقي على نقطة الاتصال | غادرت حركة المرور الحقيقية الصندوق وتم التقاط عنوان الخروج وتسميته |

<a id="what-has-carried-bytes-through-a-real-server"></a>
### ما حمل البايتات من خلال خادم حقيقي

تمت الإضافة بواسطة `test/tunnel`. يتم تنفيذ كل مخطط يقبله المحلل اللغوي من النهاية إلى النهاية
مقابل مثيل حقيقي للأشعة السينية، تم إنشاؤه من تبعية هذه الوحدة الخاصة و
يتم تحميلها من خلال نفس اللودر الذي يستخدمه `internal/engine`. جانب العميل هو
مسار المنتج، بدون تعديل: `link.Parse`، ثم `xcfg.Build`، ثم
`engine.Engine.Start`. لا يوجد تكوين مكتوب بخط اليد.

| البروتوكول | النقل | الأمن | يحمل طلب HTTP |
|---|---|---|---|
| VLESS | برنامج التعاون الفني (الخام) | لا شيء | نعم |
| VMess | برنامج التعاون الفني (الخام) | لا شيء | نعم |
| Shadowsocks، aes-256-gcm | برنامج التعاون الفني (الخام) | لا شيء | نعم |
| الجوارب | برنامج التعاون الفني (الخام) | لا شيء | نعم |
| Trojan | برنامج التعاون الفني (الخام) | TLS، مثبت بواسطة الملخص | نعم |
| Hysteria2، والاسم المستعار `hy2` | كويك | TLS، مثبت بواسطة الملخص | نعم |
| NaiveProxy | HTTP/2 | TLS | نعم |
| ShadowTLS v3 | tcp (raw) | TLS + Shadowsocks | نعم |
| Mieru | tcp (raw) | Mieru | نعم |
| Juicity | QUIC | TLS | نعم |
| Hysteria 1 | QUIC | TLS | نعم |
| ShadowsocksR | tcp (raw) | aes-256-ctr | نعم |
| نفق DNS (dnstt) | DNS / UDP | Noise | نعم |
| Tor | tcp (raw) | Tor | نعم |
| TUIC v5 | QUIC | TLS، مثبت بواسطة الملخص | نعم |
| AnyTLS | برنامج التعاون الفني (الخام) | TLS، مثبت بواسطة الملخص | نعم |
| WireGuard | UDP | WireGuard | نعم |
| AmneziaWG | UDP | AmneziaWG | نعم |

أربعة عناصر تحكم توقف الطلب الذي تخطى النفق من المرور، والأربعة جميعهم
تشغيل بدلا من التأكيد في النثر. لا يتم إخبار العميل أبدًا بمكان وجوده
Origin، ويتم إعطاؤه اسم `.invalid` ومنفذ الشرك. الاسم
لا يمكن حلها، ويقول الجناح ذلك بصوت عالٍ إذا كان هناك محلل على الجهاز
يجيب عليه على أي حال. يتحقق الأصل من مكان معالجة الطلب، وليس فقط
أنه وصل. يقوم الشرك بإحصاء عدد الزيارات الخاصة به، ويجب إضافة طلب عبر النفق
لا شيء. `TestEveryCarriageProofCanFail` و
`TestTheProofRejectsARequestThatDidNotGoThroughTheTunnel` هي التي تصنع تلك الأشياء
تسيطر على الأدلة بدلا من النية.

اقرأ كل صف في حدوده فقط. لا يغطي الصف إلا النقل والأمان المذكورين في أعمدته. لا يوجد صف يختبر REALITY، لأن جانب الخادم فيه يحتاج إلى هدف مصافحة حقيقي. اختُبر Shadowsocks مع aes-256-gcm فقط، لأن شفرات 2022 تسلك مسارًا آخر في الشيفرة. الصفوف الستة من VLESS إلى Hysteria2 تحمل طلب TCP فقط، ويكون UDP associate فيها متوقفًا. كل شيء يجري على loopback، لذلك لا يُسجَّل عنوان IP للخروج ولا يمكن تسجيله.

الصفوف الأربعة الأخيرة أحدث وتختلف عن الفقرة أعلاه. تصل TUIC وWireGuard وAmneziaWG إلى الخادم عبر UDP، وقد اختُبرت الأربعة أيضًا بحزم UDP. تُختبر TUIC وAnyTLS على خوادم مبنية من مكتباتها الخاصة لا من xray-core.

الصفوف الثمانية فوق TUIC v5 هي الأحدث. وقد اختُبرت Mieru وJuicity وHysteria 1 وShadowsocksR أيضًا بحزم UDP. يعمل صف نفق DNS أمام خادم `dnstt` العام. ويستخدم صف Tor برنامجًا بديلًا عن `tor`، فلا يعمل أي Tor حقيقي في هذا الاختبار الآلي.

يقرأ `TestEveryProtocolTheParserAcceptsIsDrivenEndToEnd` المخطط المقبول
قائمة من مصدر `internal/link`، لذلك لا يمكن إضافة مخطط آخر
بدون صف هنا.

<a id="what-has-actually-been-proven-on-hardware"></a>
### ما تم إثباته بالفعل على الأجهزة

يوضح الجدول أدناه ما اجتازته حركة المرور الحقيقية مع التقاط عنوان IP للخروج. ذلك
ليس ما يقبله المحلل اللغوي، وليس ما تحمله مجموعة الاسترجاع.

| البروتوكول | النقل | الأمن | ثبت نهاية إلى نهاية |
|---|---|---|---|
| VLESS | برنامج التعاون الفني (الخام) | REALITY | نعم، على ثلاثة خوادم منفصلة |
| VLESS | دبليو إس (ويب سوكيت) | لا شيء، بالإضافة إلى تشفير VLESS | نعم |
| VLESS | دبليو إس (ويب سوكيت) | TLS | نعم، من خلال CDN |
| VLESS | httpupgrade | TLS | نعم، من خلال CDN |
| VLESS | xhttp | TLS | نعم |
| VLESS | tcp (raw) | REALITY | نعم، على Windows 11 وعلى Raspberry Pi 5 مع هاتف؛ فُحص الخروج على الحاسوب، 23 ديسمبر 2026 |
| TUIC v5 | QUIC | TLS | نعم، على نقطة اتصال Windows 11 مع هاتف؛ كان الخروج هو الخادم، 23 ديسمبر 2026 |
| VMess، Trojan، Shadowsocks، الجوارب، الهستيريا2، AnyTLS، WireGuard، AmneziaWG, NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor, DNS | أي | أي | لا |

تم إثبات كل هذه الأشياء من خلال تشغيل متصفح حقيقي على هاتف حقيقي متصل بـ
نقطة اتصال. تم الحصول على عنوان الخروج من مصدرين مستقلين ومطابقته
إلى الخادم أسماء التكوين. تم استخدام ثلاثة خوادم مختلفة و
أعاد كل منها عنوانًا مختلفًا، لذا لا يمكن إجراء قراءة متكررة أو مخزنة مؤقتًا
مخطئ لنفق العمل.

الصفان المؤرخان في 23 ديسمبر 2026 من اختبار لاحق مع خادم واحد، والفقرة أعلاه لا تصفهما. في TUIC على Windows 11، أظهرت صفحة فحص IP على الهاتف والفحص على الحاسوب الخادمَ نفسه. وفي VLESS مع REALITY على Windows 11 وعلى Raspberry Pi 5، فُحص عنوان الخروج على الحاسوب نفسه، وعمل الهاتف عبر نقطة الاتصال.

والصف الذي لم يثبت ليس ادعاء بالكسر. ومن الادعاء بذلك
لم يشاهد أحد حزمة تخرج من النهاية البعيدة، وهو شيء مختلف
والشيء الوحيد الذي يعامله هذا المشروع كدليل. وثيقة المحرك لكل منهما
النقل ينتج IS مثبتًا كملف ذهبي، لذا تغيير في كيفية واحد
يظهر مؤلف على شكل فرق. وهذا يثبت أن الوثيقة مستقرة ولا تقول شيئًا
حول ما إذا كان النقل يتصل.

<a id="why-a-row-with-no-transport-security-is-still-encrypted"></a>
### لماذا لا يزال الصف الذي لا يحتوي على أمان النقل مشفرًا

يدور العمود `security` أعلاه حول الطبقة المغلفة حول النقل، و
`none` لا يعني "عدم وجود تشفير". وهذا يعني عدم وجود TLS ولا REALITY. الذي - التي
يستحق أن نكون دقيقين بشأنه، لأن قراءته بالطريقة الأخرى ستكون مثيرة للقلق
وقراءتها بسخاء شديد ستكون أسوأ.

VLESS في حد ذاته لا يحمل أي تشفير. إنه بروتوكول عديم الجنسية يتوقع
الطبقة الموجودة أسفلها لتوفير السرية، والتي عادة ما تكون REALITY أو
TLS. رابط VLESS عبر WebSocket مع `security=none` ولن يكون هناك أي شيء آخر
نص عادي على السلك، وسيتم إثبات عنوان الخروج أثناء كل حزمة
كان قابلاً للقراءة بواسطة أي شيء على المسار.

ما يجعل هذا الصف آمنًا هو تشفير VLESS، الموجود في الرابط
المعلمة `encryption=`. وهو عبارة عن تبادل مفاتيح هجين، ML-KEM-768 لـ
مقاومة ما بعد الكم مع X25519، المطبقة على طبقة VLESS نفسها
وليس تحتها. لذلك يتم تشفير حركة المرور، ويتم تشفيرها بواسطة
شيء مصمم للبقاء آمنًا ضد المهاجم الذي يسجله اليوم و
لديه جهاز كمبيوتر الكم في وقت لاحق. رابط يحمل `encryption=none` AND
`security=none` ليس لديه أي منهما، ولا شيء آخر يشفّره.

يعمل أيضًا الإعداد غير المشفَّر: VLESS إلى خادم عام بلا TLS ولا REALITY ولا VLESS Encryption، وSOCKS إلى خادم عام، وShadowsocksR بالشيفرة `none`. وتحذّر اللوحة من أن مزود الإنترنت يستطيع رؤية أسماء المواقع التي تزورها وعناوينها، ونسخ بيانات الدخول الموجودة في الإعداد، وقراءة أي صفحة ليست HTTPS. اطلب إعدادًا فيه TLS أو REALITY. ويُرفض تزييف SNI وتقسيم TLS مع مثل هذا الإعداد.

هذا ليس إطار عمل بروتوكول الضوضاء (noiseprotocol.org). لا شيء في هذا
الجهاز، في محلل ارتباط المشاركة المباع، أو في المحرك الذي ينفذ الضوضاء.
تظهر كلمة "ضوضاء" في تكوين xray-core لشيء غير ذي صلة،
حشو حركة المرور بالبايتات العشوائية لتغيير شكلها على السلك، وهو
التعتيم وليس المصافحة. الشيء الذي يعطي هذا الصف
السرية هي تشفير VLESS، والاسم مهم لأن الاثنين
تقديم ضمانات مختلفة.

تم قياسه وليس افتراضه بتاريخ 30-08-2026. لا تقوم هذه الحزمة بإعادة بناء ملف
المجال الصادر حسب المجال. إنه يعيد تسلسل ما أنتجه المحلل اللغوي، و
تسير إعدادات البروتوكول على شكل نقطة غير شفافة. ولهذا السبب المعلمة
ينجو. ولهذا السبب أيضًا لن ينكسر أي شيء إذا توقف عن البقاء: لا يوجد حقل
سيكون مفقودًا، ولن يتغير أي نوع، ولن يلاحظ أي اختبار آخر، بينما
حمل النفق حركة مرور المستخدم بشكل واضح مع بقاء كل فحص باللون الأخضر.
`TestVLESSEncryptionSurvivesIntoTheEngineDocument` في `internal/link` هو
Guard، وقد تمت مشاهدته وهو يفشل في مواجهة هذا التخفيض الصامت من قبل
تم الاحتفاظ به.

<a id="a-certificate-name-that-did-not-match-and-the-client-side-fix"></a>
### اسم الشهادة غير متطابق، والإصلاح من جانب العميل

نتيجة واحدة تستحق التسجيل، لأنه خطأ هذا الجهاز بشكل صحيح
يرفض الورق. أشار تكوينان إلى عنوان الخادم الخاص
بينما يحمل اسم TLS الخاص بـ CDN أمامه. أفاد المحرك:

```
transport/internet/httpupgrade: failed to dial request ...
  tls: failed to verify certificate: x509: certificate is valid for
  <the apex>, not <the cdn subdomain>
```

هذه شهادة لا تتطابق حقًا مع الاسم المطلوب، و
رفض ذلك هو السلوك الذي تريده. قبول ذلك يعني أن النفق يمكن أن يفعل ذلك
يتم إنهاؤها بأي شيء يحمل أي شهادة.

السبب والإصلاح كلاهما من جانب العميل، ولا يوجد تغيير في الخادم
مطلوب. يحمل رابط المشاركة اسمين يفترض الأشخاص أن عليهما مطابقتهما والقيام به
ليس:

```
sni   the name TLS validates the certificate against
host  the name the server routes the request on, an HTTP header
```

الروابط الفاشلة تحمل اسم CDN في كليهما. من خلال CDN الذي يعمل،
لأن CDN يحمل شهادة لذلك. وأشار مباشرة إلى الأصل ذلك
لا يمكن، لأن الأصل يحمل شهادة للقمة فقط. اضبط `sni` على
الاسم الذي تحمله الشهادة بالفعل، واترك `host` كاسم
مسارات الخادم على:

```
sni=example.com          host=cdn.example.com
```

تم القياس بتاريخ 30-08-2026. رابطان فشلا بسبب خطأ في الشهادة
فوق كل من متصل بعد ذلك تغيير واحد. تم التقاط عناوين الخروج من
مصدرين مستقلين ومتطابقين مع خوادمهم الخاصة، وتسريب DNS و
تم تمرير الشيكات المغلقة الفاشلة في نفس التشغيل.

لذا، إذا فشلت عملية النقل فقط عند الإشارة مباشرة إلى الأصل، قارن `sni`
ضد الأسماء البديلة لموضوع شهادة المنشأ قبل الشك
النقل. `openssl s_client -connect <address>:443 -servername <name>`
يطبع ما يقدمه الخادم بالفعل.

<a id="the-panel-takes-a-pasted-link-and-not-an-image"></a>
### تأخذ اللوحة رابطًا تم لصقه وليس صورة

إن إسقاط صورة QR موصوف في التصميم، القسم 5.2، وهو **ليس كذلك
تم التنفيذ**. `internal/panel/qr` هو برنامج تشفير فقط، ولا يوجد معالج فيه
يقرأ `internal/panel` التحميل متعدد الأجزاء. رمز الاستجابة السريعة الذي تنتجه اللوحة هو
الذي يقوم الهاتف بمسحه ضوئيًا للانضمام إلى نقطة الاتصال. [`internal/panel/view.go`](https://github.com/Iman/caspian/blob/main/internal/panel/view.go) يبنيها
مع `qr.Encode` و`qr.WiFiJoin`، لذلك لا توجد مكتبة صور ولا توجد خدمة عن بعد
المعنية.



[الإنجليزية: HTTP/2، HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar#http2-and-http3-are-carried-under-a-different-name) | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports#protocols-and-transports) | [فارسی: HTTP/2، HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#http2-and-http3-are-carried-under-a-different-name) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#protocols-and-transports) | [الروسية: HTTP/2، HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#http2-and-http3-are-carried-under-a-different-name) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#protocols-and-transports) | [مثل: HTTP/2، HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#http2-and-http3-are-carried-under-a-different-name) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#protocols-and-transports)

<!-- Caspian guide navigation -->

أدلة Caspian: [الإعداد والبروتوكولات المدعومة](https://github.com/Iman/caspian/wiki/Home.ar) · [انتحال SNI للتحايل على DPI: الإعداد والحدود](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ar).

</div>


<!-- English-source-sha256: 5733355af3ab7936493ea5cf33e5354889499939f0d24fbb108c3982a6de291f -->
