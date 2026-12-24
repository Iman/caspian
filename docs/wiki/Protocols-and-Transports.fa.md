<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur)

</div>

<div dir="rtl" align="right">

<a id="protocols-and-transports"></a>
# پروتکل‌ها و ترابری‌ها

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این راهنما از README پیشین گرفته شده است. اندازه‌گیری‌ها تاریخ اصلی خود را دارند. جابه‌جایی مستندات به معنی اجرای آزمون تازه نیست.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-you-can-paste-and-what-it-will-refuse"></a>
## چه چیزی را می‌توانید پیست کنید و چه چیزی رد می‌شود

کانفیگ را خودتان می‌آورید. موارد زیر آن چیزی است که کاسپین می‌پذیرد. این موارد از کدی گرفته شده‌اند که پذیرش را انجام می‌دهد، نه از فهرست خواسته‌ها. هر ردیف با `internal/link` و نسخه مشخص موتور اندازه‌گیری شده است.

| | کار می‌کند | رد می‌شود |
|---|---|---|
| لینک‌ها | `vless://` `vmess://` `ss://` `socks://` `trojan://` `hysteria2://` `hy2://` `tuic://` `anytls://` `wireguard://` `naive+https://` `mierus://` `mieru://` `juicity://` `hysteria://` `ssr://` | `naive+quic://` `snell://` `ssh://` |
| سندهای پیست‌شده | YAML از Clash و Clash.Meta، کانفیگ کامل JSON از xray یا آرایه‌ای JSON از آن‌ها (کانفیگ "Custom" در v2rayN یا v2rayNG، اشتراک BPB ارائه‌شده برای xray)، فهرست لینک‌ها با هر لینک در یک سطر، محتوای اشتراک base64، sing-box JSON، SIP008، فایل `.conf` از WireGuard / AmneziaWG | نشانی اشتراک، سند Clash پیچیده در base64، کانفیگ JSON از xray که پروکسی آن از راه یک outbound دیگر وصل می‌شود، متنی که سطر اول آن توضیح (comment) باشد |
| ترابری‌ها | `raw` (که `tcp` هم نوشته می‌شود)، `ws`، `grpc`، `httpupgrade`، `xhttp` (یا `splithttp`)، `kcp` و `mkcp` | `h2`، `h3`، `http`، `quic`، `gun` |
| امنیت | `none`، `tls`، `reality` | `xtls` (نوع قدیمی)، `allowInsecure` |
| flow در VLESS | `xtls-rprx-vision`، `xtls-rprx-vision-udp443`، یا هیچ | هر مقدار دیگر |

`h2` و `h3` در ستون ردشده‌ها **نام** ترابری هستند. خود HTTP/2 و HTTP/3 منتقل می‌شوند: با `type=xhttp` و `security=tls`، و مقدار ALPN در TLS تعیین می‌کند کدام‌یک. [HTTP/2 و HTTP/3 با نام دیگری منتقل می‌شوند](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#http2-and-http3-are-carried-under-a-different-name) را ببینید.

شش مورد معمولاً کاربران را غافلگیر می‌کند، برای همین اینجا آمده‌اند، نه در پانویس:

فهرست، همه موردها را عرضه می‌کند. اگر چهل سرور پیست کنید، پنل آن‌ها را فهرست می‌کند تا یکی را انتخاب کنید. تا وقتی انتخاب نکرده‌اید، اولی به کار می‌رود. `ss://` و `socks://` اطلاعات کاربر را به شکل base64 می‌خواهند و نوشتن ساده `method:password@host` رد می‌شود. REALITY فقط روی `raw`، `xhttp` و `grpc` کار می‌کند. بنابراین ترکیب آن با WebSocket را موتور همان هنگام پیست کردن رد می‌کند و خطا به بعد نمی‌ماند. `security=` در اینجا باید با حروف کوچک نوشته شود، هرچند خود موتور به آن اهمیتی نمی‌دهد. `TLS` با حروف بزرگ به صورت `none` به شما گزارش می‌شود. پارامتر `plugin=` در لینک `ss://` بدون هیچ پیامی نادیده گرفته می‌شود. و نشانی اشتراکی که در کادر کانفیگ پیست شود رد می‌شود، چون آن کادر فقط کانفیگ می‌پذیرد. نشانی را در کادر اشتراک کنار آن وارد کنید. کاسپین آن را فقط وقتی دکمه را بزنید و از راه تونل دریافت می‌کند.

از کانفیگ کامل JSON در xray فقط پروکسی آن خوانده می‌شود. هر شیء یک مورد در فهرست است و نام آن از فیلد remarks گرفته می‌شود. از هر شیء، outbound دارای برچسب proxy برداشته می‌شود و اگر نباشد، نخستین outbound با پروتکل پروکسی. تنظیمات جریان (stream settings) آن همان‌طور که نوشته شده حفظ می‌شود، از جمله finalmask، گزینه‌های سوکت، سرآیند HTTP روی TCP و اثر انگشت TLS، ALPN و نام سرور. ورودی‌ها (inbounds)، مسیریابی، DNS، سیاست‌ها و outboundهای دیگر کانفیگ نادیده گرفته می‌شوند، چون خود کاسپین درباره آن‌ها تصمیم می‌گیرد. کانفیگی که سرور پروکسی نداشته باشد رد می‌شود، مانند موردی از BPB که پروکسی آن یک outbound از نوع freedom است. پروکسی زنجیرشده از راه outbound دیگر با dialer proxy یا proxy settings هم رد می‌شود. به جای آن، fragment را در finalmask خود پروکسی بگذارید. BPB هم آن را همین‌طور می‌نویسد.

تصویر کامل، از جمله اینکه کدام موارد داده واقعی منتقل کرده‌اند و کدام روی سخت‌افزار با ثبت IP خروجی به صورت سرتاسری اثبات شده‌اند، در بخش [پروتکل‌ها و ترابری‌ها](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#protocols-and-transports) آمده است. این‌ها سه ادعای متفاوت‌اند و این پروژه اجازه نمی‌دهد با هم آمیخته شوند.

<a id="new-methods-and-formats"></a>
## روش‌ها و قالب‌های تازه

روش‌ها و قالب‌های تازه در نسخه v0.3.0 هستند.

WireGuard، AmneziaWG، TUIC v5 و AnyTLS را می‌توانید پیست و اجرا کنید. sing-box JSON و SIP008 را هم همین‌طور. پروفایل Clash می‌تواند پروکسی‌های `wireguard`، `tuic` و `anytls` هم داشته باشد. در فهرست، لینک‌های نوع تازه پس از نوع‌های قدیمی شماره‌گذاری می‌شوند. بنابراین انتخاب ذخیره‌شده، سرور خود را حفظ می‌کند.

هر چهار روش TCP و UDP را منتقل می‌کنند. آزمون‌های خودکار در `test/tunnel` ترافیک را از سرورهایی عبور می‌دهند که از کتابخانه‌های عمومی ساخته شده‌اند. تنظیمی که محل یا شیوه اتصال شما را تغییر دهد و کاسپین نتواند آن را رعایت کند، رد می‌شود و بی‌صدا حذف نمی‌شود.

### WireGuard

یک فایل `.conf` از WireGuard، لینک `wireguard://`، یک endpoint از نوع `wireguard` در sing-box یا پروکسی `wireguard` در Clash را پیست کنید.

```
[Interface]
PrivateKey = CLIENT_PRIVATE_KEY
Address = 10.66.0.2/32

[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0
Endpoint = 192.0.2.1:51820
```

رد می‌شود: بیش از یک peer؛ `AllowedIPs` بدون `0.0.0.0/0`؛ کلید ناموجود یا نادرست؛ `PostUp`، `Table`، `FwMark` و سطرهای دیگری که فرمان اجرا می‌کنند یا مسیریابی را تغییر می‌دهند. سطر `DNS` نادیده گرفته می‌شود، چون کاسپین درباره DNS تصمیم می‌گیرد. اتصال به سرور روی UDP است، بنابراین شبکه‌ای که UDP را مسدود کند آن را هم مسدود می‌کند.

### AmneziaWG

فایل `.conf` را همراه سطرهای AmneziaWG آن پیست کنید. کاسپین `Jc`، `Jmin`، `Jmax`، `S1`، `S2`، `H1` تا `H4`، `I1` تا `I5`، `J1` تا `J3` و `Itime` را می‌خواند.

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

رد می‌شود: `S3`، `S4` و بازه‌های سرآیند که تنظیم‌های تازه‌تری هستند، و همه مواردی که برای WireGuard رد می‌شوند. اتصال به سرور روی UDP است.

### TUIC v5

یک لینک `tuic://`، outbound از نوع `tuic` در sing-box یا پروکسی `tuic` در Clash را پیست کنید.

```
tuic://11111111-2222-4333-8444-555555555555:PASSWORD@192.0.2.1:443?alpn=h3&congestion_control=bbr&sni=example.com
```

پارامترهایی که از لینک خوانده می‌شوند `congestion_control`، `udp_relay_mode`، `alpn`، `sni`، `allow_insecure` و `pcs` هستند. هر چیز دیگری رد می‌شود، و همچنین `disable_sni` و `token` نسخه 4. گواهی بررسی می‌شود و موتور `allow_insecure=1` را رد می‌کند. اتصال به سرور روی UDP است.

### AnyTLS

یک لینک `anytls://`، outbound از نوع `anytls` در sing-box یا پروکسی `anytls` در Clash را پیست کنید.

```
anytls://PASSWORD@192.0.2.1:443/?sni=example.com
```

پارامترهایی که از لینک خوانده می‌شوند `sni`، `insecure`، `alpn`، `fp` و `pcs` هستند. TLS روی TCP لازم است و موتور `insecure=1` را رد می‌کند. اتصال به سرور روی TCP است. UDP درون همین اتصال منتقل می‌شود، بنابراین سرور باید UDP روی TCP نسخه 2 را پشتیبانی کند.

### sing-box JSON و SIP008

از سند sing-box فقط سرورها برداشته می‌شوند: outboundها و endpointهای WireGuard. مسیریابی، DNS و گروه‌های آن نادیده گرفته می‌شوند. `detour`، تسهیم (multiplexing)، گواهی کلاینت یا مبهم‌سازی ناشناخته رد می‌شود. از سند SIP008 همه سرورها برداشته می‌شوند و سروری که به افزونه نیاز داشته باشد رد می‌شود.

```json
{"outbounds":[{"type":"tuic","server":"192.0.2.1","server_port":443,
  "uuid":"11111111-2222-4333-8444-555555555555","password":"PASSWORD",
  "tls":{"enabled":true,"server_name":"example.com"}}]}
```

```json
{"version":1,"servers":[{"server":"192.0.2.1","server_port":8388,
  "method":"aes-256-gcm","password":"PASSWORD"}]}
```

### محدودیت‌ها

جعل SNI برای هیچ‌یک از این روش‌ها به کار نمی‌رود. پنل پاسخ دادن سرور را با باز کردن یک اتصال TCP بررسی می‌کند. این کار را برای سروری که روی UDP در دسترس است (WireGuard، AmneziaWG، TUIC v5، Juicity، Hysteria 1، Hysteria2 و Mieru روی UDP) و برای تونل DNS یا Tor انجام نمی‌دهد. بنابراین از کار افتاده بودن چنین سروری هنگام شروع گزارش نمی‌شود.

### هشت روش دیگر

هشت روش دیگر را هم می‌توانید پیست و اجرا کنید: NaiveProxy، ShadowTLS، Mieru، Juicity، Hysteria 1، ShadowsocksR، Tor با بریج و تونل DNS. وضعیت آزمون آن‌ها در [وضعیت آزمون](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#test-status) آمده است.

| روش | چه چیزی پیست شود |
|---|---|
| NaiveProxy | لینک `naive+https://`، فایل `config.json` از naiveproxy، یا `naive` در sing-box |
| ShadowTLS | مورد `shadowsocks` در sing-box با `detour` به `shadowtls`، یا `ss` در Clash با `shadow-tls` |
| Mieru | لینک `mierus://` یا `mieru://`، یا `mieru` در Clash |
| Juicity | لینک `juicity://` |
| Hysteria 1 | لینک `hysteria://`، کانفیگ کلاینت JSON، یا `hysteria` در Clash یا sing-box |
| ShadowsocksR | لینک `ssr://` یا `ssr` در Clash |
| Tor | خط‌های بریج، هر کدام در یک سطر: `obfs4`، `webtunnel`، `meek_lite` یا ساده. چند سطر یک مورد است |
| تونل DNS | یک شیء JSON که در ادامه آمده است |

تونل DNS لینک استاندارد ندارد، نه در dnstt و نه در VayDNS. بنابراین کاسپین یک شیء JSON ویژه خود را می‌پذیرد. `transport` یکی از `udp`، `dot` یا `doh` است. `resolver` به صورت `host:port` است، یا برای `doh` یک نشانی `https`. `username` و `password` اختیاری‌اند و برای پروکسی SOCKS5 پشت سرور تونل هستند. اگر `vaydns` برابر `true` باشد، قالب انتقال VayDNS انتخاب می‌شود. کاسپین resolver را بیرون از تونل مسیریابی می‌کند.

```json
{"dnstunnel":{"domain":"t.example.com","publicKey":"SERVER_PUBLIC_KEY_64_HEX",
  "transport":"doh","resolver":"https://doh.example.com/dns-query"}}
```

Tor را باید خودتان نصب کنید. کاسپین آن را همراه ندارد و دانلود هم نمی‌کند. ShadowTLS، NaiveProxy، تونل DNS و Tor ترافیک UDP را منتقل نمی‌کنند. Mieru به ساعت درست نیاز دارد. ShadowsocksR حفاظت امروزی ندارد و رمز `none` آن هیچ چیزی را رمز نمی‌کند. NaiveProxy در اینجا Chromium نیست و آسان‌تر شناسایی می‌شود. `juicity-server` بسته‌های UDP را به 2048 بایت کوتاه می‌کند.

در ShadowTLS، NaiveProxy، تونل DNS و Tor، ترافیک UDP دستگاه‌های شما دور ریخته می‌شود و هرگز مستقیم فرستاده نمی‌شود. ترجمه نام‌ها همچنان کار می‌کند، چون کاسپین پرسش‌ها را روی TCP و از راه پروکسی از resolverهای خود می‌پرسد. سرور Hysteria 1 یا ShadowsocksR که UDP آن خاموش باشد، ترجمه نام را از کار می‌اندازد، چون کاسپین در این روش‌ها از resolverهای خود روی UDP می‌پرسد.

رد می‌شود: `faketcp` و `wechat-video` برای Hysteria 1؛ بریج‌های `snowflake` و هر خط بریج دارای `proxy=` یا `targets=`؛ ShadowTLS نسخه 1؛ و پروفایلی که بررسی گواهی را خاموش کند.

پیش از روشن کردن، Tor را نصب کنید: `apt install tor obfs4proxy` در Debian، Ubuntu و Raspberry Pi OS (از مخزن Tor Project)، `dnf install tor obfs4` در Fedora، `brew install tor obfs4proxy` یا `sudo port install tor` در macOS، و Tor Expert Bundle که در `C:\Program Files\Tor` در Windows باز شده باشد. MacPorts بسته `obfs4proxy` ندارد، بنابراین در آن فقط بریج‌های ساده کار می‌کنند. بریج‌های `webtunnel` به `lyrebird` نیاز دارند. اگر چیزی کم باشد، پنل مراحل را نشان می‌دهد. شروع به کار Tor ممکن است تا سه دقیقه طول بکشد.

<a id="test-status"></a>
## وضعیت آزمون

وضعیت در تاریخ 23 دسامبر 2026.

- همه روش‌های تازه، به جز تونل DNS، آزمونی را با یک سرور واقعی روی اینترنت، از Linux و با دستگاه تونل خاموش، گذراندند. این آزمون برای ترافیک وب، و برای UDP در روش‌هایی که آن را منتقل می‌کنند، موفق بود.
- Tor فقط با بریج `obfs4` آزمایش شد.
- یک گوشی روی Windows 11 از هات‌اسپات با VLESS REALITY و با TUIC استفاده کرد.
- یک گوشی روی Raspberry Pi 5 از هات‌اسپات با VLESS REALITY استفاده کرد، در حالی که اینترنت و هات‌اسپات هر دو روی وای‌فای داخلی در 2.4 گیگاهرتز بودند.

آزمایش نشده است:

- تونل DNS روی سرور واقعی.
- سایر روش‌های تازه از راه هات‌اسپات.
- ارائه‌دهنده تجاری.
- بریج‌های `webtunnel` و `meek_lite`.
- سرعت.
- کاسپین روی کامپیوتری که Docker هم اجرا می‌کند.
- هات‌اسپات macOS با این نسخه.

در Windows، اگر سرویس کاسپین از کار بیفتد، هات‌اسپات متوقف می‌شود و کامپیوتر دوباره از اتصال اینترنت خودش استفاده می‌کند.

<a id="protocols-and-transports-1"></a>
## پروتکل‌ها و ترابری‌ها

هر لینک سه چیز جداگانه را در خود دارد و بهتر است آن‌ها را از هم جدا بدانید: پروتکل پروکسی، ترابری که آن را حمل می‌کند و لایه رمزنگاری دور آن ترابری. لینک VLESS روی WebSocket با TLS و لینک VLESS روی TCP ساده با REALITY یک پروتکل هستند که از دو راه متفاوت به همان نوع سرور می‌رسند. خطاهایشان هم متفاوت است.

پروتکل‌های پروکسی همان طرح‌های فهرست‌شده در بالا هستند. بیشتر مثال‌های این سند VLESS است، چون REALITY برای آن ساخته شده است. هیچ چیز در کاسپین ویژه آن نیست. تجزیه‌کننده یک توصیف می‌سازد، `internal/xcfg` سند موتور را پیرامون آن می‌سازد و بقیه برنامه نمی‌داند کدام پروتکل را منتقل می‌کند.

ترابری‌ها از xray-core هستند و در تجزیه‌کننده همراه کد نام برده شده‌اند:

- `tcp` که `raw` هم نوشته می‌شود
- `ws` برای WebSocket
- `httpupgrade`
- `xhttp`، پروتکلی که پیش‌تر SplitHTTP نام داشت. هر دو املا خوانده می‌شوند
- `grpc`
- `kcp` و `mkcp` برای mKCP

`h2`، `http`، `h3` و `quic` در این فهرست نیستند. نسخه مشخص موتور که این پروژه به کار می‌برد آن‌ها را حذف کرده است. بنابراین لینکی که یکی از آن‌ها را بخواهد رد می‌شود و منتقل نمی‌شود، و `TestRemovedTransportsAreRefusedWithASentence` در `internal/link` این رد را تضمین می‌کند.

خوانایی پیام رد به مسیر ورود کانفیگ بستگی دارد. سند Clash که یکی از این‌ها را نام ببرد، جمله‌ای درباره ترابری دریافت می‌کند. همان ترابری در پارامتر `type=` یک لینک، پیام کلی "nothing in the pasted text was a proxy link this box understands" را می‌دهد که درست است ولی کمکی نمی‌کند.
`TestRemovedTransportInAURIIsReportedLessWell` این تفاوت را ثبت می‌کند تا کاستی شناخته‌شده‌ای باشد، نه یک غافلگیری.

<a id="http2-and-http3-are-carried-under-a-different-name"></a>
### HTTP/2 و HTTP/3 با نام دیگری منتقل می‌شوند

رد شدن `type=h2` یا `type=quic` به این معنی نیست که کاسپین نمی‌تواند از آن‌ها استفاده کند. فقط نوشتن آن‌ها تغییر کرده است. XHTTP جای هر دو را گرفته است و نسخه HTTP را از ALPN در TLS انتخاب می‌کند، نه از نام ترابری:

| چه می‌خواهید | چه بنویسید |
|---|---|
| HTTP/3، که همان QUIC است | `type=xhttp` با `security=tls`، `alpn=h3` و `mode=stream-one` |
| HTTP/2 | `type=xhttp` با `security=tls` و هر ALPN که دقیقاً `h3` نباشد |
| QUIC، بدون XHTTP | یک لینک `hysteria2://` که زیرساخت آن QUIC است و `alpn=h3` لازم دارد |

کلیدها دست‌نخورده به موتور می‌رسند: `internal/xcfg` خروجی (outbound) را به صورت JSON بسته نگه می‌دارد و آن را رمزگشایی نمی‌کند. بنابراین `alpn`، `mode`، `xmux` و بخش تنظیم QUIC درست همان‌طور که پیست شده‌اند می‌رسند.

چهار نکته تعیین می‌کند که h3 بگیرید یا بی‌صدا چیز دیگری:

`alpn` باید دقیقاً یک مقدار باشد و آن مقدار `h3` باشد. نوشتن `alpn=h3,h2` بدون هیچ هشداری HTTP/2 می‌دهد، چون موتور فهرستی با هر طول دیگر را درخواست نسخه 2 می‌داند. REALITY هر جا باشد HTTP/2 را تحمیل می‌کند. بنابراین REALITY و h3 با هم جمع نمی‌شوند و ترکیبشان به جای خطا h2 می‌دهد. `mode` باید صریح تنظیم شود، چون مقدار پیش‌فرض به `packet-up` می‌رسد، نه شکل `stream-one` که موتور آن را جایگزین QUIC می‌نامد. و `downloadSettings`، برای جدا کردن بارگذاری و دریافت، همراه `mode: stream-one` رد می‌شود؛ این ترکیب به `stream-up` نیاز دارد.

یک تداخل در واژه‌ها را باید صریح گفت، چون به تناقض می‌ماند: `type=h3` رد می‌شود و `alpn=h3` لازم است. این دو فیلدهای متفاوتی هستند. اولی ترابری‌ای را نام می‌برد که دیگر وجود ندارد؛ دومی پروتکلی را نام می‌برد که درون TLS توافق می‌شود.

کاسپین این کانفیگ‌ها را می‌پذیرد و اعتبارسنجی می‌کند. هنوز از اینجا در برابر سرور زنده اجرا نشده‌اند. پس این ردیف را توانایی موتور بدانید، نه چیزی که این پروژه کار کردن آن را دیده است.

لایه امنیت `reality`، `tls` یا `none` است.

همه ترکیب‌ها به یک اندازه سودمند نیستند. REALITY معمولاً با TCP ساده به کار می‌رود، چون تمام روش آن قرض گرفتن دست‌دهی TLS یک وب‌سایت واقعی است و پیچیدن آن در یک لایه TLS دیگر این هدف را از بین می‌برد. WebSocket، HTTPUpgrade و XHTTP برای این هستند که در چشم بازرس اتصال مانند ترافیک معمولی وب به نظر برسند و معمولاً به همان دلیلی که یک وب‌سایت معمولی TLS دارد، با TLS به کار می‌روند. درباره WebSocket با `security=none` دو بار فکر کنید. در شبکه بدون رمز است و فقط وقتی معقول است که چیز دیگری رمزنگاری را انجام دهد، مانند CDN که TLS را پیش از سرور پایان می‌دهد.

<a id="three-different-claims-kept-apart"></a>
### سه ادعای متفاوت که جدا نگه داشته می‌شوند

تمایز زیر مهم‌ترین مطلب این سند است. پیش از ردیف‌ها، عنوان ستون‌ها را بخوانید.

| ادعا | پشتوانه آن | ارزش آن |
|---|---|---|
| تجزیه‌کننده آن را می‌پذیرد | `internal/link` و یک سند مرجع (golden) موتور که در مخزن ثبت شده است | سند پایدار است. هیچ اتصالی برقرار نشده است |
| داده منتقل می‌کند | `test/tunnel`، یک سرور واقعی xray-core روی loopback | ترافیک از پروتکل گذشته است. نه IP خروجی، نه دستگاه کاسپین و نه اینترنت |
| سرتاسر اثبات شده است | `test/hardware`، یک گوشی واقعی روی هات‌اسپات | ترافیک واقعی از دستگاه خارج شده و نشانی خروجی ثبت و نام برده شده است |

<a id="what-has-carried-bytes-through-a-real-server"></a>
### آنچه از یک سرور واقعی داده منتقل کرده است

این بخش با `test/tunnel` اضافه شده است. هر طرحی که تجزیه‌کننده می‌پذیرد، سرتاسر در برابر یک نمونه واقعی xray-core اجرا می‌شود که از وابستگی خود این ماژول ساخته و با همان بارکننده‌ای بار شده که `internal/engine` به کار می‌برد. سمت کلاینت، مسیر خود محصول و بدون تغییر است: `link.Parse`، سپس `xcfg.Build`، سپس
`engine.Engine.Start`. هیچ کانفیگی دستی نوشته نشده است.

| پروتکل | ترابری | امنیت | یک درخواست HTTP را منتقل می‌کند |
|---|---|---|---|
| VLESS | tcp (raw) | none | بله |
| VMess | tcp (raw) | none | بله |
| Shadowsocks, aes-256-gcm | tcp (raw) | none | بله |
| SOCKS | tcp (raw) | none | بله |
| Trojan | tcp (raw) | TLS، تأیید گواهی با چکیده مشخص | بله |
| Hysteria2 و نام دیگر آن `hy2` | QUIC | TLS، تأیید گواهی با چکیده مشخص | بله |
| NaiveProxy | HTTP/2 | TLS | بله |
| ShadowTLS v3 | tcp (raw) | TLS + Shadowsocks | بله |
| Mieru | tcp (raw) | Mieru | بله |
| Juicity | QUIC | TLS | بله |
| Hysteria 1 | QUIC | TLS | بله |
| ShadowsocksR | tcp (raw) | aes-256-ctr | بله |
| تونل DNS (dnstt) | DNS / UDP | Noise | بله |
| Tor | tcp (raw) | Tor | بله |
| TUIC v5 | QUIC | TLS، تأیید گواهی با چکیده مشخص | بله |
| AnyTLS | tcp (raw) | TLS، تأیید گواهی با چکیده مشخص | بله |
| WireGuard | UDP | WireGuard | بله |
| AmneziaWG | UDP | AmneziaWG | بله |

چهار کنترل مانع می‌شوند درخواستی که تونل را دور زده است قبول شود، و هر چهار اجرا می‌شوند، نه اینکه فقط در متن ادعا شوند. به کلاینت هرگز گفته نمی‌شود مبدأ (origin) کجاست و به او یک نام `.invalid` و پورت یک طعمه داده می‌شود. این نام قابل ترجمه نیست و اگر resolver دستگاه با این حال به آن پاسخ دهد، مجموعه آزمون این را آشکارا می‌گوید. مبدأ بررسی می‌کند که درخواست به کجا نشانی داده شده است، نه فقط اینکه رسیده است. طعمه برخوردهای خود را می‌شمارد و درخواست تونل‌شده نباید هیچ برخوردی به آن اضافه کند. `TestEveryCarriageProofCanFail` و
`TestTheProofRejectsARequestThatDidNotGoThroughTheTunnel` این کنترل‌ها را از نیت به شاهد تبدیل می‌کنند.

هر ردیف را در همان محدوده خودش بخوانید. هر ردیف فقط ترابری و امنیتی را پوشش می‌دهد که در ستون‌های خودش آمده است. هیچ ردیفی REALITY را اجرا نمی‌کند، چون سمت سرور آن به یک مقصد دست‌دهی واقعی نیاز دارد. Shadowsocks فقط aes-256-gcm است، چون رمزهای 2022 از مسیر کد دیگری می‌گذرند. شش ردیف VLESS تا Hysteria2 فقط یک درخواست TCP منتقل می‌کنند و UDP associate در آن‌ها خاموش است. همه چیز روی loopback است، بنابراین هیچ IP خروجی ثبت نمی‌شود و نمی‌تواند ثبت شود.

چهار ردیف آخر تازه‌ترند و با بند بالا تفاوت دارند. TUIC، WireGuard و AmneziaWG روی UDP به سرور می‌رسند و هر چهار مورد با دیتاگرام‌های UDP هم اجرا شدند. TUIC و AnyTLS در برابر سرورهایی اجرا می‌شوند که از کتابخانه‌های خودشان ساخته شده‌اند، نه از xray-core.

هشت ردیف بالای TUIC v5 از آن‌ها هم تازه‌ترند. Mieru، Juicity، Hysteria 1 و ShadowsocksR با دیتاگرام‌های UDP هم اجرا شدند. ردیف تونل DNS در برابر سرور عمومی `dnstt` اجرا می‌شود. ردیف Tor به جای `tor` از یک برنامه جایگزین استفاده می‌کند، بنابراین در این آزمون خودکار هیچ Tor واقعی اجرا نمی‌شود.

`TestEveryProtocolTheParserAcceptsIsDrivenEndToEnd` فهرست طرح‌های پذیرفته‌شده را از کد منبع `internal/link` می‌خواند. بنابراین طرح دیگری را نمی‌توان بدون افزودن ردیف در اینجا اضافه کرد.

<a id="what-has-actually-been-proven-on-hardware"></a>
### آنچه واقعاً روی سخت‌افزار اثبات شده است

جدول زیر مواردی است که ترافیک واقعی با ثبت IP خروجی از آن‌ها گذشته است. نه فهرست پذیرفته‌های تجزیه‌کننده است و نه آنچه مجموعه آزمون loopback منتقل می‌کند.

| پروتکل | ترابری | امنیت | اثبات سرتاسری |
|---|---|---|---|
| VLESS | tcp (raw) | REALITY | بله، روی سه سرور جداگانه |
| VLESS | ws (WebSocket) | none، همراه VLESS Encryption | بله |
| VLESS | ws (WebSocket) | TLS | بله، از راه CDN |
| VLESS | httpupgrade | TLS | بله، از راه CDN |
| VLESS | xhttp | TLS | بله |
| VLESS | tcp (raw) | REALITY | بله، روی Windows 11 و روی Raspberry Pi 5 با یک گوشی؛ خروجی روی کامپیوتر بررسی شد، 23 دسامبر 2026 |
| TUIC v5 | QUIC | TLS | بله، روی هات‌اسپات Windows 11 با یک گوشی؛ خروجی همان سرور بود، 23 دسامبر 2026 |
| VMess, Trojan, Shadowsocks, SOCKS, Hysteria2, AnyTLS, WireGuard, AmneziaWG, NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor, DNS | هر نوع | هر نوع | خیر |

هر یک از این‌ها با کار کردن با یک مرورگر واقعی روی یک گوشی واقعی متصل به هات‌اسپات اثبات شد. نشانی خروجی از دو منبع مستقل ثبت و با سروری که کانفیگ نام می‌برد تطبیق داده شد. سه سرور متفاوت به کار رفت و هر کدام نشانی متفاوتی برگرداند. بنابراین یک خوانش تکراری یا ذخیره‌شده را نمی‌توان به جای تونل کارا گرفت.

دو ردیف دارای تاریخ 23 دسامبر 2026 از آزمون دیرتری با یک سرور آمده‌اند و بند بالا آن‌ها را توصیف نمی‌کند. برای TUIC روی Windows 11، صفحه بررسی IP روی گوشی و بررسی روی کامپیوتر هر دو سرور را نشان دادند. برای VLESS با REALITY روی Windows 11 و روی Raspberry Pi 5، نشانی خروجی روی خود کامپیوتر بررسی شد و گوشی از راه هات‌اسپات کار کرد.

ردیفی که اثبات نشده است به معنی ادعای خراب بودن نیست. به این معنی است که کسی خروج بسته‌ای را از سر دیگر ندیده است. این دو با هم فرق دارند و این پروژه فقط دیدن آن را شاهد می‌داند. سند موتور که هر ترابری تولید می‌کند به صورت فایل مرجع (golden) ثبت شده است، بنابراین تغییر در شیوه ساخت آن در diff دیده می‌شود. این پایداری سند را ثابت می‌کند و درباره وصل شدن ترابری چیزی نمی‌گوید.

<a id="why-a-row-with-no-transport-security-is-still-encrypted"></a>
### چرا ردیف بدون امنیت ترابری همچنان رمز شده است

ستون `security` در بالا درباره لایه‌ای است که **دور** ترابری پیچیده می‌شود و `none` در آن به معنی «بدون رمزنگاری» نیست. به معنی نبود TLS و REALITY است. باید این را دقیق گفت، چون برداشت وارونه نگران‌کننده است و برداشت بیش از حد خوش‌بینانه بدتر.

VLESS به خودی خود رمزنگاری ندارد. پروتکلی بدون حالت است که انتظار دارد لایه زیرین محرمانگی را فراهم کند و آن لایه معمولاً REALITY یا TLS است. لینک VLESS روی WebSocket با `security=none` و بدون چیز دیگر، در شبکه بدون رمز **خواهد بود**: نشانی خروجی اثبات می‌شود، در حالی که همه بسته‌ها برای هر چیزی در مسیر خواندنی‌اند.

آنچه آن ردیف را امن می‌کند VLESS Encryption است که در پارامتر `encryption=` لینک قرار دارد. یک تبادل کلید ترکیبی است: ML-KEM-768 برای مقاومت پساکوانتومی همراه با X25519، که در خود لایه VLESS اعمال می‌شود، نه زیر آن. پس ترافیک رمز می‌شود و رمزنگاری آن طوری طراحی شده است که در برابر مهاجمی که امروز ترافیک را ضبط کند و بعدها رایانه کوانتومی داشته باشد امن بماند. لینکی که هم `encryption=none` و هم `security=none` داشته باشد هیچ‌کدام را ندارد و چیز دیگری هم آن را رمز نمی‌کند.

کانفیگ بدون رمزنگاری هم اجرا می‌شود: VLESS به سرور عمومی بدون TLS، REALITY یا VLESS Encryption، SOCKS به سرور عمومی و ShadowsocksR با رمز `none`. پنل هشدار می‌دهد که ارائه‌دهنده اینترنت می‌تواند نام‌ها و نشانی سایت‌های بازدیدشده را ببیند، اطلاعات ورود داخل کانفیگ را کپی کند و هر صفحه‌ای را که HTTPS نباشد بخواند. کانفیگ TLS یا REALITY بخواهید. برای چنین کانفیگی، جعل SNI و تقسیم TLS رد می‌شوند.

این، چارچوب Noise Protocol Framework (noiseprotocol.org) **نیست**. هیچ چیز در کاسپین، در تجزیه‌کننده لینک همراه کد یا در موتور، Noise را پیاده نمی‌کند. واژه "noise" در تنظیمات xray-core برای چیز دیگری به کار می‌رود: افزودن بایت‌های تصادفی به ترافیک برای تغییر شکل آن در شبکه. این مبهم‌سازی است، نه دست‌دهی. آنچه به این ردیف محرمانگی می‌دهد VLESS Encryption است و نام مهم است، چون این دو تضمین‌های متفاوتی می‌دهند.

این موضوع در 2026-08-30 **اندازه‌گیری** شده است و فرض نیست. این بسته خروجی (outbound) را فیلد به فیلد بازسازی نمی‌کند. آنچه تجزیه‌کننده ساخته است دوباره سریال‌سازی می‌شود و تنظیمات پروتکل به صورت یک بلوک بسته همراه آن می‌رود. به همین دلیل پارامتر حفظ می‌شود. به همین دلیل هم اگر روزی حفظ نشود، چیزی خراب دیده نمی‌شود: هیچ فیلدی کم نمی‌شود، هیچ نوعی تغییر نمی‌کند و هیچ آزمون دیگری متوجه نمی‌شود، در حالی که تونل ترافیک کاربر را بدون رمز منتقل می‌کند و همه بررسی‌ها همچنان سبزند.
`TestVLESSEncryptionSurvivesIntoTheEngineDocument` در `internal/link` نگهبان آن است و پیش از نگه داشتن، شکست آن در برابر همین تنزل بی‌صدا دیده شد.

<a id="a-certificate-name-that-did-not-match-and-the-client-side-fix"></a>
### نام گواهی نامنطبق و اصلاح آن در سمت کلاینت

یک نتیجه ارزش ثبت دارد، چون خطایی است که کاسپین به درستی از پوشاندن آن خودداری می‌کند. دو کانفیگ به نشانی خود سرور اشاره می‌کردند ولی نام TLS مربوط به CDN جلوی آن را داشتند. موتور گزارش داد:

<div dir="ltr" align="left">

    transport/internet/httpupgrade: failed to dial request ...
      tls: failed to verify certificate: x509: certificate is valid for
      <the apex>, not <the cdn subdomain>

</div>

این گواهی واقعاً با نام درخواست‌شده منطبق نیست و رد کردن آن همان رفتار درست است. پذیرفتنش یعنی هر کسی با هر گواهی می‌توانست تونل را پایان دهد.

علت و راه حل هر دو در سمت کلاینت است و هیچ تغییری در سرور لازم نیست. یک لینک دو نام دارد که مردم گمان می‌کنند باید یکی باشند و چنین نیست:

<div dir="ltr" align="left">

    sni   the name TLS validates the certificate against
    host  the name the server routes the request on, an HTTP header

</div>

لینک‌های ناموفق نام CDN را در **هر دو** داشتند. از راه CDN این کار می‌کند، چون CDN گواهی آن نام را دارد. وقتی مستقیم به مبدأ وصل شوید نمی‌تواند کار کند، چون مبدأ فقط برای دامنه اصلی (apex) گواهی دارد. `sni` را روی نامی بگذارید که گواهی واقعاً دارد و `host` را همان نامی بگذارید که سرور بر پایه آن مسیریابی می‌کند:

<div dir="ltr" align="left">

    sni=example.com          host=cdn.example.com

</div>

در 2026-08-30 **اندازه‌گیری** شد. دو لینکی که با خطای گواهی بالا شکست خورده بودند، هر دو پس از همین یک تغییر وصل شدند. نشانی‌های خروجی از دو منبع مستقل ثبت و با سرورهای خودشان تطبیق داده شدند و آزمون‌های نشت DNS و توقف ترافیک در همان اجرا قبول شدند.

بنابراین اگر ترابری فقط هنگام اتصال مستقیم به مبدأ شکست می‌خورد، پیش از مشکوک شدن به ترابری، `sni` را با نام‌های جایگزین (subject alternative names) گواهی مبدأ مقایسه کنید. `openssl s_client -connect <address>:443 -servername <name>` آنچه سرور واقعاً ارائه می‌دهد را چاپ می‌کند.

<a id="the-panel-takes-a-pasted-link-and-not-an-image"></a>
### پنل لینک پیست‌شده می‌پذیرد، نه تصویر

انداختن تصویر QR در پنل در بخش 5.2 طراحی توصیف شده است و **پیاده‌سازی نشده است**. `internal/panel/qr` فقط سازنده کد است و هیچ بخشی در `internal/panel` بارگذاری چندبخشی (multipart) را نمی‌خواند. کد QR که پنل می‌سازد همان کدی است که گوشی برای پیوستن به هات‌اسپات اسکن می‌کند. [`internal/panel/view.go`](https://github.com/Iman/caspian/blob/main/internal/panel/view.go) آن را با `qr.Encode` و `qr.WiFiJoin` می‌سازد. بنابراین هیچ کتابخانه تصویر و هیچ سرویس راه دوری دخیل نیست.

[English: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports#http2-and-http3-are-carried-under-a-different-name) | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports#protocols-and-transports) | [فارسی: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#http2-and-http3-are-carried-under-a-different-name) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#protocols-and-transports) | [Русский: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#http2-and-http3-are-carried-under-a-different-name) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#protocols-and-transports) | [中文: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#http2-and-http3-are-carried-under-a-different-name) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#protocols-and-transports)

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>

<!-- English-source-sha256: 5733355af3ab7936493ea5cf33e5354889499939f0d24fbb108c3982a6de291f -->
