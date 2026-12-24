<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Panel-and-Configuration) | [فارسی](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) | [Русский](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ru) | [中文](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh) | [العربية](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.tr) | [اردو](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ur)

</div>

<div dir="rtl" align="right">

<a id="panel-and-configuration"></a>
# پنل و تنظیمات

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

اگر مرورگر انتخابی را ذخیره نکرده باشد، پنل به زبان انگلیسی باز می‌شود. برای رفتن به فارسی یا برگشتن به انگلیسی، از فهرست زبان در بالای صفحه استفاده کنید و **اعمال** (Apply) را بزنید. این انتخاب در همان مرورگر می‌ماند، در صفحه ورود و صفحه راهنما هم همین‌طور. فهرست زبان بدون JavaScript کار می‌کند. در صفحه‌های باریک، سربرگ و پیوندها در چند سطر چیده می‌شوند تا در عرض صفحه جا شوند.

> این راهنما از README قبلی آمده است. اندازه‌گیری‌ها تاریخ اصلی خود را دارند. این جابه‌جایی مستندات به معنی اجرای آزمون تازه نیست.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="the-controls-and-which-one-to-press"></a>
## دکمه‌های کنترل: کدام را بزنید

پنل سه کنترل دارد که کار دستگاه را تغییر می‌دهند. دو تا از آن‌ها اینترنت دستگاه‌های وصل به هات‌اسپات
را قطع می‌کنند، ولی یک کار نیستند. این بخش نوشته شده است، چون تفاوت آن‌ها پیش‌تر فقط در کد منبع
نوشته شده بود و کسی که گوشی در دست دارد نمی‌تواند آن را بخواند.

```mermaid
stateDiagram-v2
    [*] --> Off
    Off --> Running: POST /power on=1
    Running --> Off: POST /power on=0
    Running --> TrafficCut: POST /cut cut=1
    TrafficCut --> Running: POST /cut cut=0
    Running --> Running: POST /recover
    TrafficCut --> Off: the machine restarts
    Running --> Off: the machine restarts

    note right of Off
        The privileged service replays the
        journal at startup and starts nothing.
    end note
    note right of TrafficCut
        Hotspot up. Devices joined.
        Panel reachable. Nothing forwarded.
    end note
```

<a id="the-switch-post-power"></a>
### کلید روشن و خاموش، `POST /power`

کلید، کل دستگاه را روشن و خاموش می‌کند (در پنل: **روشن کن** و **خاموش کن**). هنگام خاموش کردن،
دستور `Stop` سرویس دارای دسترسی مدیر اجرا می‌شود و پنج کار را به ترتیب انجام می‌دهد:

1. موتور را متوقف می‌کند
2. نقطه دسترسی (access point) و سرور DHCP و DNS کنار آن را متوقف می‌کند
3. فایل‌های تنظیمی را که برای آن دو ساخته شده بود پاک می‌کند
4. اگر کاسپین رادیو را باز (unblock) کرده باشد، دوباره آن را می‌بندد
5. فهرست ثبت‌شده تغییرها (journal) را اجرا می‌کند تا همه چیز برگردد

[`internal/privsvc/start.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/start.go)، تابع `stopLocked`، و
[`internal/hotspot/supervisor.go`](https://github.com/Iman/caspian/blob/main/internal/hotspot/supervisor.go)، تابع `Supervisor.Stop` را ببینید.

نتیجه مهم، مورد دوم است. شبکه وای‌فای از بین می‌رود. همه دستگاه‌های وصل از آن جدا می‌شوند، از جمله
گوشی کسی که دکمه را زده است.

<a id="the-cut-post-cut"></a>
### قطع ترافیک، `POST /cut`

این کنترل (در پنل: **قطع ترافیک دستگاه‌ها**) فقط ترافیکی را قطع می‌کند که کاسپین برای آن دستگاه‌ها
عبور می‌دهد. یک مجموعه قاعده nftables را با مجموعه دیگری عوض می‌کند. [`internal/privsvc/cut.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/cut.go)،
تابع `setForward`، و [`internal/netcfg/nftables.go`](https://github.com/Iman/caspian/blob/main/internal/netcfg/nftables.go)، تابع `RulesetFor` را ببینید.

دو مجموعه قاعده فقط در زنجیره forward با هم فرق دارند.
آزمون `TestForwardCut_DiffersFromNormalOnlyInTheForwardChain` این را با مقایسه سطر به سطر
زنجیره‌های input، output، prerouting و postrouting بررسی می‌کند. در حالت قطع، زنجیره forward
هیچ چیزی را نمی‌پذیرد. یک قاعده drop صریح همراه با توضیح دلیل دارد، تا کسی که قاعده‌های فعال را
می‌خواند بفهمد چرا ترافیک متوقف است و فقط با نبودن قاعده‌ها روبه‌رو نشود:

    iifname "wlan0" drop comment "client traffic cut by the user"

زنجیره input تغییر نمی‌کند. بنابراین کاسپین همچنان به DHCP روی پورت 67، به DNS روی پورت DNS
دستگاه‌ها و به پنل روی پورت خودش پاسخ می‌دهد، همه از رابط هات‌اسپات. موتور و نقطه دسترسی متوقف
نمی‌شوند. دستگاه‌ها وصل می‌مانند، آدرس خود را نگه می‌دارند و همچنان می‌توانند پنل را باز کنند.
آزمون: `TestForwardCut_StopsClientsAndKeepsThePanelReachable`.

<a id="why-the-difference-decides-which-one-you-can-press-from-a-phone"></a>
### کدام دکمه را می‌توانید از گوشی بزنید

پنل به طور پیش‌فرض فقط روی آدرس هات‌اسپات در دسترس است. باز شدن آن از شبکه‌ای که خود کامپیوتر
به آن وصل است، تنظیمی است که کاربر باید روشن کند و در حالت پیش‌فرض خاموش است.
[`internal/panel/listen.go`](https://github.com/Iman/caspian/blob/main/internal/panel/listen.go)، تابع `BindAddrs`، و
[`internal/state/state.go`](https://github.com/Iman/caspian/blob/main/internal/state/state.go)، مقدار `PanelOnLAN` را ببینید.

پس کسی که فقط یک گوشی وصل به هات‌اسپات دارد، می‌تواند قطع ترافیک را از همان گوشی لغو کند. اما
نمی‌تواند خاموش کردن دستگاه را از آن گوشی لغو کند، چون با خاموش شدن، شبکه‌ای که با آن به پنل
وصل بود از بین رفته است. بنابراین قطع ترافیک، توقف اضطراری است که کاربر را بدون دسترسی رها
نمی‌کند. برای برگشتن هم لازم نیست دستگاه دوباره به وای‌فای وصل شود، چون چیزی از بین نرفته است.

وقتی ترافیک باید همین حالا متوقف شود و می‌خواهید بعد دوباره برقرارش کنید، **قطع ترافیک دستگاه‌ها**
را بزنید. فوری است، تأیید نمی‌خواهد و تا وقتی فعال است صفحه آن را آشکارا نشان می‌دهد. وقتی کارتان
با دستگاه تمام شده، یا می‌خواهید آداپتور وای‌فای به شبکه قبلی خود برگردد، کلید را خاموش کنید.
از گوشی وصل به هات‌اسپات، کلید را به عنوان توقف اضطراری نزنید.

دو نکته کوچک، چون متن کوتاه روی صفحه ممکن است دیده نشود.
نکته اول: اگر کاسپین روشن نباشد، قطع ترافیک پذیرفته نمی‌شود و پنل دلیل آن را روشن می‌گوید، نه
به شکل یک خطای نامشخص. ترافیکی برای متوقف کردن وجود ندارد. همچنین قاعده‌ای که نام رابط هات‌اسپاتی
را ببرد که وجود ندارد، تغییری در دستگاهی است که قرار است در حالت خاموش دست‌نخورده بماند.
`errNotRunning` و خطای `not-running` را ببینید. نکته دوم: قطع ترافیک فقط در حافظه نگه داشته می‌شود
و در هیچ فایلی نوشته نمی‌شود، پس با راه‌اندازی دوباره کامپیوتر از بین می‌رود. این عمدی است: کسی که
نمی‌داند چرا اینترنتش قطع شده، با کشیدن دوشاخه برق آن را برمی‌گرداند. اما راه‌اندازی دوباره،
کاسپین را روشن نمی‌کند. سرویس دارای دسترسی مدیر هنگام شروع، فهرست تغییرها را اجرا می‌کند و
چیزی را شروع نمی‌کند. [`cmd/caspian/serve_priv.go`](https://github.com/Iman/caspian/blob/main/cmd/caspian/serve_priv.go) را ببینید. پس راه‌اندازی دوباره، قطع
ترافیک را پاک می‌کند ولی کاسپین خاموش می‌ماند. ترافیک وقتی برمی‌گردد که کلید را روشن کنید.

<a id="the-recovery-control-post-recover"></a>
### دکمه بازیابی، `POST /recover`

کنترل سوم (در پنل: **برگرداندن و دوباره راه‌اندازی**) راه خلاص شدن از گیر کردن دستگاه است، بدون
راه‌اندازی دوباره کامپیوتر و بدون ترمینال. همه چیز را متوقف می‌کند، فهرست تغییرها را اجرا می‌کند تا
هر رابط شبکه، مسیر و قاعده دیوار آتش که کاسپین تغییر داده بود برگردد، و سپس با تنظیمات ذخیره‌شده
دوباره شروع می‌کند. `Service.Recover` همان `recoverToCleanMachine` است و پس از آن همان `Start`
که کلید استفاده می‌کند. پس بازیابی، راه دومی برای شروع کردن نیست که بتواند متفاوت رفتار کند.

این دکمه به دلیل یک روز اندازه‌گیری وجود دارد. در 2026-08-30 دستگاه بارها به وضعیت‌هایی رسید که
فقط کسی با دسترسی SSH می‌توانست آن‌ها را رفع کند: رابطی که یک شروع ناموفق ساخته بود و هرگز پاک
نشده بود، آدرسی که از رابط برداشته شده بود، و سطری در فهرست تغییرها که پس از یک شروع ناموفق مانده
بود. همه این‌ها با اجرای دوباره آنچه از قبل نوشته شده رفع می‌شوند، و هیچ‌کدام از پنل در دسترس نبود.

این دکمه عمداً کامپیوتر را دوباره راه‌اندازی نمی‌کند و هیچ‌یک از دو واحد systemd را هم دوباره
راه‌اندازی نمی‌کند، پس پنل و هر اتصال SSH برقرار می‌مانند. اما نقطه دسترسی را متوقف و دوباره شروع
می‌کند. بنابراین دستگاه وصل به هات‌اسپات از شبکه جدا می‌شود و وقتی هات‌اسپات برگشت دوباره وصل می‌شود.

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: راه‌اندازی و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>


<!-- English-source-sha256: a8e4593b041147f8a67533ec5f1eb75b6017a32cf457d4ea6151af7a8232382b -->
