<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Architecture) | [فارسی](https://github.com/Iman/caspian/wiki/Architecture.fa) | [Русский](https://github.com/Iman/caspian/wiki/Architecture.ru) | [中文](https://github.com/Iman/caspian/wiki/Architecture.zh) | [العربية](https://github.com/Iman/caspian/wiki/Architecture.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Architecture.tr) | [اردو](https://github.com/Iman/caspian/wiki/Architecture.ur)

</div>

<div dir="rtl" align="right">

<a id="architecture-and-data-flow"></a>
# معماری و جریان داده

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این راهنما از README پیشین گرفته شده است. اندازه‌گیری‌ها تاریخ اصلی خود را دارند. جابه‌جایی مستندات به معنی اجرای آزمون تازه نیست.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="architecture"></a>
## معماری

<a id="two-processes-one-binary"></a>
### دو فرایند، یک فایل اجرایی

یک فایل اجرایی در دو نقش اجرا می‌شود و نقش با زیرفرمان انتخاب می‌شود. این جداسازی برای آن است که خطا در بخشی که ورودی کاربر را تجزیه می‌کند و HTTP سرویس می‌دهد، خطا در بخشی که دسترسی root دارد نباشد. عنوان "Two processes, one binary" در [`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md) بیان ثابت آن است.

```mermaid
flowchart LR
    subgraph device["A device joined to the hotspot"]
        BR["Browser<br/>port 8088 on the hotspot address"]
    end

    subgraph panelproc["caspian serve --panel, runs as the caspian account"]
        PANEL["internal/panel<br/>routes, sessions, wording, rendering"]
        STATE["internal/state<br/>the only writer of state.json"]
        LINK1["internal/link<br/>parse the pasted share link"]
        ENG1["internal/engine<br/>Validate only, opens no socket"]
    end

    subgraph privproc["caspian serve --privileged, runs as root"]
        SVC["internal/privsvc<br/>Service.Start, Stop, Cut, Restore, Recover"]
        XCFG["internal/xcfg<br/>compose the engine document"]
        NETCFG["internal/netcfg<br/>routes, nftables, the teardown journal"]
        HOT["internal/hotspot<br/>hostapd and dnsmasq"]
        ENG2["internal/engine<br/>xray-core, in this process"]
    end

    BR --> PANEL
    PANEL --> STATE
    PANEL --> LINK1
    PANEL --> ENG1
    PANEL -->|"/run/caspian/priv.sock<br/>0660 root:caspian"| SVC
    SVC --> XCFG
    SVC --> NETCFG
    SVC --> HOT
    SVC --> ENG2
```

[`cmd/caspian/main.go`](https://github.com/Iman/caspian/blob/main/cmd/caspian/main.go) این دو نقش را در متن راهنمای خود چاپ می‌کند:

<div dir="ltr" align="left">

    caspian serve --privileged     root: routes, firewall, access point, engine
    caspian serve --panel          the caspian user: the web panel, nothing privileged

</div>

<a id="the-socket-and-why-the-vocabulary-is-closed"></a>
### سوکت، و دلیل بسته بودن فهرست عمل‌ها

[`internal/panel/priv.go`](https://github.com/Iman/caspian/blob/main/internal/panel/priv.go) قاعده‌ای را بیان می‌کند که کل این جداسازی برای آن است: "A
privileged helper that takes a path and an argument list from its client is not
a boundary; it is a way to run anything as root." معنای آن این است: برنامه کمکی ممتازی که مسیر و فهرست آرگومان را از کلاینت خود بگیرد، مرز امنیتی نیست؛ راهی است برای اجرای هر چیزی با دسترسی root. نقطه‌ویرگول از خود نویسندگان است. جمله عیناً نقل شده است، چون بازنویسی یک قاعده، خود آن قاعده نیست.

بنابراین پنل نمی‌تواند بگوید «این را اجرا کن». فقط می‌تواند یکی از هشت عمل را نام ببرد و بخش ممتاز تعیین می‌کند هر کدام چه معنایی دارد. `panel.Actions` همان مجموعه بسته است و اگر متدی بدون نام در فهرست به رابط اضافه شود، `TestActionVocabularyMatchesTheInterface` شکست می‌خورد.

| عمل | کار بخش ممتاز | دستگاه را تغییر می‌دهد |
|---|---|---|
| `detect` | گزارش رابط‌ها، محدودیت‌های رادیو و زیرشبکه انتخاب‌شده | خیر |
| `status` | گزارش مرحله موتور، هات‌اسپات و قطع بودن یا نبودن ترافیک | خیر |
| `start` | برقرار کردن تونل و هات‌اسپات | بله |
| `stop` | خاموش کردن آن‌ها و اجرای دفتر ثبت تغییرها | بله |
| `recover` | توقف، اجرای دفتر ثبت تغییرها و شروع دوباره با همان درخواست | بله |
| `engine-log` | بازگرداندن خط‌های اخیر موتور که اطلاعات حساس آن‌ها پیشاپیش پاک شده است | خیر |
| `cut` | متوقف کردن ترافیک عبوری دستگاه‌ها و روشن نگه داشتن بقیه | بله |
| `restore` | برقرار کردن دوباره ترافیک عبوری دستگاه‌ها | بله |

یک درخواست، یک پاسخ، یک اتصال. هر پیام از یک طول 4 بایتی big-endian و سپس همان تعداد بایت JSON تشکیل می‌شود. طول پیش از تخصیص یا تجزیه هر چیزی با `maxFrameBytes` مقایسه می‌شود. بنابراین پیام بیش از اندازه بزرگ فقط چهار بایت و یک پاسخ رد هزینه دارد. فیلدهای ناشناخته JSON نادیده گرفته نمی‌شوند و رد می‌شوند. `protocolVersion` در هر درخواست بررسی می‌شود. بنابراین اگر پنل یک انتشار با سرویس ممتاز انتشار دیگری گفت‌وگو کند، پاسخ رد نام‌دار می‌گیرد، نه فیلدی که بی‌صدا با مقدار صفر خوانده شود.

در مسیر خطا فقط یک واژه برمی‌گردد: یک `panel.Fault` از مجموعه‌ای بسته، یا یک `privsvc.Refusal` از مجموعه بسته دوم. متن خطای خود موتور، کلیدهای کاربر را در خود دارد. بنابراین در بخش ممتاز ثبت و سپس کنار گذاشته می‌شود. در پاسخ هیچ فیلدی نیست که بتواند آن را حمل کند.

<a id="who-owns-which-package"></a>
### مسئولیت هر بسته کد

```mermaid
flowchart TB
    LINK["internal/link<br/>share link in, one outbound out.<br/>Carries no credential in an exported field"]
    XCFG["internal/xcfg<br/>everything around the outbound:<br/>TUN inbound, SOCKS, local DNS, routing"]
    ENGINE["internal/engine<br/>starts and stops xray-core.<br/>Redacts every line on the way in"]
    NETCFG["internal/netcfg<br/>plans the machine, generates the ruleset,<br/>journals the inverse of every change"]
    HOTSPOT["internal/hotspot<br/>renders and supervises hostapd and dnsmasq.<br/>Detects no interface, queries no radio"]
    STATE["internal/state<br/>state.json, atomically, 0600"]
    PANEL["internal/panel<br/>the web interface and the fault vocabulary"]
    PRIVSVC["internal/privsvc<br/>the order of the steps, and the readbacks"]

    PANEL --> LINK
    PANEL --> STATE
    PRIVSVC --> LINK
    PRIVSVC --> XCFG
    PRIVSVC --> NETCFG
    PRIVSVC --> HOTSPOT
    PRIVSVC --> ENGINE
    LINK --> XCFG
    XCFG --> ENGINE
```

`internal/privsvc` مقدار `StartRequest.ConfigJSON` را دوباره با `internal/link` تجزیه می‌کند و به انجام این کار از سوی پنل اعتماد نمی‌کند. همچنین رابط اینترنت را با مسیر پیش‌فرض همین دستگاه، رابط هات‌اسپات را با خروجی `iw list` همین دستگاه و کانال را با آنچه رادیو قابل استفاده گزارش کرده است مقایسه می‌کند.

<a id="where-state-lives-and-who-writes-it"></a>
### محل نگهداری وضعیت و نویسنده آن

دو نویسنده، دو فایل و هیچ فایل مشترکی. هیچ فرایندی فایل دیگری را نمی‌نویسد. بنابراین قفلی لازم نیست و نوشته‌ای هم گم نمی‌شود. عنوان "Who
writes what" در [`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md) این تصمیم و پیش‌نویس قبلی را که تغییر داد ثبت کرده است.

```mermaid
flowchart TB
    subgraph panelowns["Written only by caspian serve --panel"]
        SJ["/var/lib/caspian/state.json<br/>0600 caspian. Holds the pasted config<br/>and the hotspot passphrase"]
    end

    subgraph privowns["Written only by caspian serve --privileged"]
        JN["/var/lib/caspian-service/netcfg.journal<br/>0600 root. The inverse of every change,<br/>written before the change"]
        HC["/run/caspian/hostapd.conf<br/>0600 root, tmpfs, rewritten every start"]
        DC["/run/caspian/dnsmasq.conf<br/>0600 root, tmpfs, rewritten every start"]
    end

    subgraph nofile["Held in memory and written to no file"]
        CUT["the cut"]
        EVT["the panel's event list"]
        RING["the engine log ring"]
    end
```

بخش ممتاز هیچ فایل وضعیتی را نمی‌خواند. همه آنچه لازم دارد در درخواست شروع می‌رسد. `TestPrivsvcReadsNoStateFile` کد منبع همان بسته را بررسی می‌کند و اگر جایی فایلی از این نوع بخواند شکست می‌خورد. یک توضیح در کد چنین تضمینی نمی‌داد.

جدول کامل مسیرها، مجوزها و مالک‌ها در [`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md) است. پورت‌ها هم آنجا ثابت شده‌اند: 53 برای DNS دستگاه‌ها روی هات‌اسپات، 5354 روی loopback برای شنونده DNS موتور، 8088 برای پنل و 10808 روی loopback برای ورودی SOCKS عیب‌یابی.

<a id="how-data-flows"></a>
## جریان داده

<a id="a-pasted-share-link-becomes-a-running-tunnel"></a>
### از لینک پیست‌شده تا تونل در حال کار

`startNow` در [`internal/panel/handlers.go`](https://github.com/Iman/caspian/blob/main/internal/panel/handlers.go) ترتیب کار را مستند کرده است و همین ترتیب سه خطای کانفیگ را از هم جدا می‌کند. تا حالت 1 و حالت 2 هر دو با موفقیت نگذرند، هیچ چیز روی دستگاه دست نمی‌خورد.

```mermaid
sequenceDiagram
    autonumber
    participant U as The person at the panel
    participant PA as internal/panel
    participant LK as internal/link
    participant EN as internal/engine
    participant PS as internal/privsvc, root
    participant NC as internal/netcfg
    participant HS as internal/hotspot

    U->>PA: POST /power, on=1
    PA->>LK: link.Parse of the stored text
    Note over LK: State 1. It did not parse.<br/>The user has to fix the text.
    LK-->>PA: a Link that holds no credential in any exported field
    PA->>LK: Link.XrayConfig
    LK-->>PA: one outbound, tagged proxy, nulls removed
    PA->>EN: engine.Validate
    Note over EN: State 2. Read, and unusable as written.<br/>No socket opens. Nothing is dialled.
    PA->>PS: StartRequest over priv.sock
    PS->>PS: clock floor, re-parse, validate against this machine
    PS->>NC: Detect, then PlanNetwork
    PS->>PS: xcfg.Build, then engine.Validate again
    PS->>NC: Apply PreEngineSteps. The firewall is first.
    PS->>NC: AssertHotspotInterfaceReleased
    PS->>EN: Engine.Start. The tunnel device appears here.
    PS->>NC: Apply PostEngineSteps. Each needs the tunnel or engine listener.
    PS->>HS: Supervisor.Start: hostapd, then dnsmasq
    PS->>NC: AssertHotspotIsAccessPoint
    PS->>PS: probe the server
    Note over PS: State 3. The link was fine and the<br/>server did not answer. No rollback:<br/>the box is fully configured and blocking.
    PS-->>PA: nil, or one panel.Fault
```

سه نکته در این ترتیب اساسی است.

سند موتور به دو دلیل متفاوت دو بار ساخته می‌شود. `internal/link` فقط خروجی (outbound) را می‌سازد و نه چیز دیگری. `internal/xcfg` همه چیز پیرامون آن را می‌سازد: ورودی TUN که ترافیک دستگاه‌ها به آن می‌رسد، ورودی SOCKS محلی برای عیب‌یابی و پروکسی سیستمی موقت در macOS، شنونده DNS محلی، سیاست resolver و قاعده‌های مسیریابی. هیچ‌یک از این‌ها از چیزی که فراخوان فرستاده است گرفته نمی‌شود.

شروعی که در میانه راه شکست بخورد، کاملاً برگردانده می‌شود. دفتر ثبت تغییرها وارونه هر تغییر را از پیش دارد و آن را پیش از رسیدن تغییر به هسته روی دیسک نوشته است. شروع ناموفق، دستگاه را به همان حالتی که بود برمی‌گرداند.

پاسخ ندادن سرور به معنی دستگاه نیمه‌تنظیم‌شده نیست. همه تغییرها موفق بوده‌اند، دیوار آتش برقرار است و ترافیک عبوری دستگاه‌ها مسدود است، چون تونل چیزی منتقل نمی‌کند. بنابراین خطا گزارش می‌شود و هیچ چیز برچیده نمی‌شود.

<a id="the-network-path-of-a-client-packet"></a>
### مسیر شبکه یک بسته از دستگاه متصل

```mermaid
flowchart TB
    DEV["A joined device<br/>address from dnsmasq"] --> IF["The hotspot interface"]
    IF --> PRE["nft chain prerouting, type nat<br/>DNS on port 53 is redirected here"]
    PRE --> ROUTE{"Routing decision<br/>ip rule from the hotspot subnet<br/>lookup table 8410"}
    ROUTE -->|"tunnel route present"| TOTUN["oif is the tunnel device<br/>default route in table 8410"]
    ROUTE -->|"tunnel route withdrawn"| TOUP["oif is the uplink"]
    TOTUN --> FW1["nft chain forward, policy drop"]
    TOUP --> FW2["nft chain forward, policy drop"]
    FW1 -->|"iifname hotspot oifname tunnel<br/>ip saddr the hotspot subnet, accept"| POST["nft chain postrouting<br/>deliberately empty, no masquerade"]
    FW2 -->|"iifname hotspot oifname uplink, drop<br/>the leak block, first rule in the chain"| DROP["dropped"]
    POST --> TUN["The tunnel device<br/>a userspace netstack in the engine"]
    TUN --> OB["the outbound tagged proxy"]
    OB --> UP["The uplink<br/>a pinned host route to the server"]
    UP --> SRV["Your server"]
```

قاعده مسدودسازی نشت فقط هات‌اسپات و رابط اینترنت را نام می‌برد. با از بین رفتن تونل از کار نمی‌افتد، چون نامی از تونل نمی‌برد. همه قاعده‌هایی که ترافیک دستگاه‌ها را مجاز می‌کنند تونل را نام می‌برند. بنابراین دیگر منطبق نمی‌شوند و سیاست پیش‌فرض همه چیز را دور می‌ریزد.

همه رابط‌ها با نام تطبیق داده می‌شوند و هرگز با شماره (index). شماره هنگام بار شدن قاعده‌ها تعیین می‌شود. بنابراین قاعده‌ای که تونل را با شماره نام ببرد، وقتی تونل قطع است بار نمی‌شود و درست همان زمان است که باید برقرار باشد.

زنجیره postrouting عمداً خالی است. یک masquerade به سمت رابط اینترنت همان یک خطی است که کاسپین را بی‌صدا به یک مسیریاب معمولی تبدیل می‌کند.

<a id="what-the-tunnel-disappearing-does-to-that-path"></a>
### با ناپدید شدن تونل، بر سر این مسیر چه می‌آید

```mermaid
flowchart TB
    GONE["The tunnel stops carrying traffic"] --> Q{"Does the device still exist?"}
    Q -->|"device removed"| WD["The kernel withdraws every route through it"]
    WD --> FB["Client traffic falls back to the main table<br/>and heads for the uplink"]
    FB --> LB["The leak block matches: iifname hotspot oifname uplink, drop"]
    Q -->|"device persists with nothing servicing it"| ENTER["Traffic enters the tunnel device"]
    ENTER --> NOWHERE["Nothing reads it. It goes no further."]
    LB --> SAFE["No client traffic leaves"]
    NOWHERE --> SAFE
```

اینکه کدام شاخه رخ می‌دهد مشخص نیست. [`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md)
مشاهده‌ای از دستگاه هدف در 2026-08-30 را ثبت کرده است: `xray0` در حالی که سرویس خاموش بود، در فهرست دستگاه‌های NetworkManager با وضعیت `connected (externally)` وجود داشت. علت آن در اینجا مشخص نشد و موتور هم کد این پروژه نیست. هیچ‌یک از دو شاخه نشت ندارد و امنیت هیچ‌کدام به دانستن اینکه کدام رخ می‌دهد وابسته نیست. به همین دلیل قاعده مسدودسازی فقط هات‌اسپات و رابط اینترنت را نام می‌برد.

<a id="the-dns-path-which-is-not-the-traffic-path"></a>
### مسیر DNS، که همان مسیر ترافیک نیست

این بخشی است که بیشتر اشتباه فهمیده می‌شود. پرسش DNS دستگاه فقط مجاز نمی‌شود؛ گرفته می‌شود.

```mermaid
flowchart TB
    ASK["A joined device asks whatever resolver it was told to use,<br/>or one hardcoded into it, on port 53"]
    ASK --> RD["nft prerouting on the hotspot:<br/>udp dport 53 and tcp dport 53 redirect to :53<br/>The destination address is rewritten to this box"]
    RD --> DM["dnsmasq, bound to the hotspot interface<br/>/run/caspian/dnsmasq.conf"]
    DM -->|"its only permitted upstream is a loopback address"| LD["the engine's DNS listener<br/>127.0.0.1:5354, inbound tag local-dns-in"]
    LD --> R1["rule ruleTagLocalDNS<br/>inboundTag local-dns-in, outbound dns-out"]
    R1 --> APP["the engine's DNS app<br/>resolvers from internal/xcfg/resolvers.go"]
    APP --> R2["rule ruleTagResolvers<br/>inboundTag resolver-in, outbound proxy.<br/>Above the private-address rule"]
    R2 --> OB["the outbound tagged proxy"]
    OB --> EXIT["the resolver chain, reached from the far end of the tunnel"]
```

این زنجیره چهار ویژگی دارد و برای هر کدام چیزی آن را تضمین می‌کند.

هدایت، مقصد را بازنویسی می‌کند. بنابراین دستگاهی که resolver ثابتی در خود دارد، همین‌جا پاسخ می‌گیرد و اجازه ندارد به resolver تعیین‌شده خود برسد. سناریو: "a client cannot reach a resolver of its own choosing".

پیشنهاد DHCP همین دستگاه کاسپین را یک بار نام می‌برد و هیچ resolver دیگری را نام نمی‌برد. این مورد سناریوی جداگانه‌ای دارد، چون اشتباه در آن دیده نمی‌شود: هدایت در هر حال بسته‌ها را بازنویسی می‌کند و در شبکه چیزی نادرست به نظر نمی‌رسد. سناریو: "the box
offers itself as the resolver and never names another".

`internal/hotspot` هر upstream برای dnsmasq را که نشانی loopback نباشد رد می‌کند. مقصد غیر loopback یعنی پرسشی که بیرون از تونل از دستگاه خارج می‌شود، برای هر نامی که هر دستگاه بپرسد. شنونده DNS موتور آنجا پاسخ می‌دهد و اگر دو پورت با هم تفاوت پیدا کنند، `TestLocalDNSDefaultMatchesTheHotspotUpstream` شکست می‌خورد.
[`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md) این جفت را موردی می‌داند که بی‌صدا خراب می‌شود: اگر دو پورت متفاوت شوند، ترجمه نام در همه دستگاه‌های متصل متوقف می‌شود، در حالی که هات‌اسپات و تونل هر دو سالم به نظر می‌رسند.

قاعده‌ای که پرسش‌های خود resolver را به تونل می‌فرستد، بالاتر از قاعده‌ای است که نشانی‌های خصوصی را مستقیم می‌فرستد. بنابراین resolver دارای نشانی خصوصی هم از راه تونل در دسترس است، نه روی شبکه محلی.
`TestLocalDNSQueriesCannotFallOutToTheUplink` و `TestPrivateRangesRouteDirect` این دو نیمه را تضمین می‌کنند.

خود زنجیره resolver از سه گرداننده در سه حوزه قضایی تشکیل شده است: سرویس فیلترشده Quad9، گونه FAMILY از Cloudflare و CleanBrowsing Security.
[`internal/xcfg/resolvers.go`](https://github.com/Iman/caspian/blob/main/internal/xcfg/resolvers.go) دلیل انتخاب هر یک را ثبت کرده است و همچنین نشانی تقریباً یکسان همان گرداننده را که عمداً انتخاب نشده است. هیچ resolver گوگل در هیچ پیش‌فرضی نیست و `TestNoGoogleAnywhereInGeneratedConfigs` همه سندهای تولیدشده را برای آن بررسی می‌کند.

پورت‌های دیگر هم مدیریت می‌شوند و یکی از آن‌ها قابل مدیریت نیست:

```mermaid
flowchart LR
    DOT["DNS over TLS<br/>tcp 853"] --> REJ["reject with tcp reset,<br/>so the device falls back to port 53"]
    DOQ["DNS over QUIC<br/>udp 853"] --> DRP["drop"]
    DOH["DNS over HTTPS<br/>port 443"] --> CAR["carried through the tunnel like any HTTPS.<br/>Not a leak. Not visible to anything here."]
```

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>

<!-- English-source-sha256: 6a4d740f24a08d243a4a2c7eb298f002975b2536e04ba23a779d3ec4542b77d3 -->
