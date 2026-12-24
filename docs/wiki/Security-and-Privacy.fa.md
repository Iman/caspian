<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Security-and-Privacy) | [فارسی](https://github.com/Iman/caspian/wiki/Security-and-Privacy.fa) | [Русский](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ru) | [中文](https://github.com/Iman/caspian/wiki/Security-and-Privacy.zh) | [العربية](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Security-and-Privacy.tr) | [اردو](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ur)

</div>

<div dir="rtl" align="right">

<a id="security-and-privacy"></a>
# امنیت و حریم خصوصی

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این راهنما از README پیشین گرفته شده است. اندازه‌گیری‌ها تاریخ اصلی خود را دارند. جابه‌جایی مستندات به معنی اجرای آزمون تازه نیست.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-it-guarantees"></a>
## آنچه تضمین می‌شود

پشتوانه هر عنوان در این بخش یکی از این‌هاست: خروجی تولیدشده دیوار آتش در `internal/netcfg/testdata/`، یک آزمون نام‌دار یا اندازه‌گیری ثبت‌شده در مخزن. [`docs/BEHAVIOUR.md`](https://github.com/Iman/caspian/blob/main/docs/BEHAVIOUR.md) فهرست خوانای تعهدها است. هر عنوان آن نام یک سناریو در `test/bdd/` است و هر سناریو یک نقص تزریقی متناظر دارد. بنابراین «این آزمون می‌تواند چیزی را که ادعا می‌کند تشخیص دهد» خود نتیجه یک آزمون است.

<a id="forwarded-client-traffic-fails-closed-and-the-block-does-not-need-the-tunnel"></a>
### اگر تونل قطع شود ترافیک دستگاه‌ها متوقف می‌شود، و این مسدودسازی به تونل نیاز ندارد

سیاست پیش‌فرض زنجیره forward برابر `drop` است. نخستین قاعده آن، مسدودسازی نشت است که فقط هات‌اسپات و رابط اینترنت (uplink) را نام می‌برد:

<div dir="ltr" align="left">

~~~text
iifname "wlan0" oifname "eth0" drop comment "fail-closed: client traffic never leaves by the uplink"
~~~

</div>

همه قاعده‌هایی که ترافیک دستگاه‌ها را مجاز می‌کنند، دستگاه تونل را نام می‌برند. پس وقتی تونل ناپدید شود، آن قاعده‌ها دیگر منطبق نمی‌شوند و سیاست پیش‌فرض همه چیز را دور می‌ریزد. خود مسدودسازی با از بین رفتن تونل از کار نمی‌افتد، چون نامی از تونل نمی‌برد. همه رابط‌ها با نام تطبیق داده می‌شوند و هرگز با شماره (index). بنابراین مجموعه قاعده‌ها بدون وجود تونل هم بار می‌شود و همان زمان است که به آن نیاز است. زنجیره postrouting عمداً خالی است.

سناریو: "with the tunnel gone, nothing lets client traffic out by the uplink".
آزمون تحلیلگر پشتیبان: `TestWithoutInterfaceRemovesOnlyTheRulesNamingIt`.

<a id="the-kill-switch-covers-the-boxs-own-traffic-too"></a>
### کلید قطع (kill switch) ترافیک خود دستگاه کاسپین را هم پوشش می‌دهد

زنجیره output با سیاست `policy drop` و فهرستی نام‌دار از موارد مجاز کار می‌کند. موارد مجاز با برشمردن آنچه واقعاً روی دستگاه هدف اجرا می‌شود به دست آمده‌اند، نه با نمونه‌برداری از ترافیک. هر مورد مجاز در مجموعه قاعده تولیدشده، اندازه‌گیری توجیه‌کننده خود را همراه دارد: سوکت‌های کلاینت DHCP در NetworkManager، سرویس systemd-timesyncd، DNS، رابط loopback، دستگاه تونل، کشف همسایه IPv6 و سرور پروکسی که **با نشانی** مجاز شده است، نه با درگاه. به این ترتیب ترابری UDP روی 443 بی‌صدا از کار نمی‌افتد. یک مورد مجاز از روی استدلال اضافه شده است و نه اندازه‌گیری، و همین را هم اعلام می‌کند: پاسخ دادن دستگاه کاسپین به عنوان سرور DHCP روی هات‌اسپات. conntrack نمی‌تواند آن را پوشش دهد، چون پاسخ DHCP و درخواست آن tuple مشترکی ندارند.

آزمایش‌های تحریک و، مهم‌تر از آن، کنترل‌های منفی در `PROVENANCE.md` زیر عنوان "The three provocations, run with the policy loaded" ثبت شده‌اند. آزمون‌ها:
`TestRestrictedEgress_PermitList`،
`TestRestrictedEgress_AcceptsEstablishedBeforeItDropsAnything`،
`TestRestrictedEgress_ServerIsPermittedByAddressNotPort`.

هزینه این کار در سرآیند خود مجموعه قاعده نوشته شده است تا کسی غافلگیر نشود: وقتی کاسپین روشن است، `apt
update` از پوسته (shell) دستگاه کاسپین شکست می‌خورد.

در Windows، این محافظت از ترافیک خود کامپیوتر پس از از کار افتادن سرویس کاسپین برقرار نمی‌ماند: کامپیوتر دوباره از اتصال اینترنت خودش استفاده می‌کند. اندازه‌گیری‌شده در 23 دسامبر 2026.

<a id="there-is-an-emergency-cut-that-does-not-take-the-hotspot-with-it"></a>
### قطع اضطراری وجود دارد که هات‌اسپات را خاموش نمی‌کند

خاموش کردن کاسپین هات‌اسپات را هم خاموش می‌کند و گوشی‌ای که دکمه را می‌زند قطع می‌شود. به همین دلیل کنترل جداگانه‌ای هست که ترافیک عبوری دستگاه‌ها را متوقف می‌کند و هات‌اسپات، DHCP، DNS و پنل را روشن نگه می‌دارد.
[`internal/privsvc/cut.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/cut.go) و عمل `cut` پنل در [`internal/panel/priv.go`](https://github.com/Iman/caspian/blob/main/internal/panel/priv.go) را ببینید.

وضعیت قطع فقط در زمان اجرا وجود دارد و هرگز روی دیسک نوشته نمی‌شود. بنابراین کشیدن برق آن را لغو می‌کند. آزمون‌ها: `TestCuttingClientTrafficLeavesTheWayBack`،
`TestACutIsNeverWrittenDown`، `TestACutDoesNotSurviveARestart`،
`TestForwardCut_StopsClientsAndKeepsThePanelReachable`.

برای آشنایی با کنترل‌ها و آنچه هر یک متوقف می‌کند، [پنل و تنظیمات](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) را ببینید.

<a id="it-reads-the-interface-back-from-the-kernel-instead-of-trusting-a-process"></a>
### کاسپین به جای اعتماد به یک فرایند، وضعیت رابط را از هسته بازمی‌خواند

شروع شدن یک فرایند دلیل کار کردن آن نیست. این خطا واقعاً رخ داده است. سرآیند [`internal/privsvc/readback.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/readback.go) ثبت کرده است که در 2026-08-30 سرویس خود را در حال اجرا با هات‌اسپات روی `wlan0` گزارش کرد، در حالی که `wlan0` هنوز کلاینت شبکه خانه بود. hostapd فرایندی زنده بود که سوکت کنترل آن پاسخ نمی‌داد. گوشی‌ای در همان اتاق یازده شبکه را فهرست کرد که شبکه ما در میانشان نبود. و dnsmasq به دستگاه فرد دیگری روی شبکه محلی شخص دیگری پاسخ DHCPNAK می‌داد.

هیچ چیز اجازه ندارد به رابط هات‌اسپات متصل (bind) شود تا وقتی که `netcfg.AssertHotspotInterfaceReleased` آزاد بودن آن را ثابت کند. هیچ چیز هم خود را در حال اجرا گزارش نمی‌کند تا وقتی که `AssertHotspotIsAccessPoint` بازخوانی کند که یک نقطه دسترسی با نام مورد انتظار در حال پخش است. آزمون‌ها:
`TestNothingBindsToTheHotspotInterfaceUntilItIsProvedFree`،
`TestTheServiceDoesNotReportRunningUntilTheAccessPointReadsBackAsOne`،
`TestAnAccessPointBroadcastingAnotherNameIsNotOurs`،
`TestTheReleaseIsReadBackBeforeAnythingBindsAndTheAccessPointAfter`.

<a id="you-get-your-wifi-back"></a>
### وای‌فای شما به حالت قبل برمی‌گردد

هر تغییر شبکه، همراه با وارونه آن، **پیش از** اعمال تغییر در `/var/lib/caspian-service/netcfg.journal` نوشته می‌شود. هنگام خاموش کردن، این وارونه‌ها به ترتیب معکوس اجرا می‌شوند. این سابقه روی دیسک است، نه در حافظه. بنابراین با کشته شدن فرایند یا قطع برق از بین نمی‌رود. دستگاهی که در میانه تغییرها از کار افتاده باشد، پیش از بررسی دستگاه یا اعمال هر چیز تازه، این سابقه را اجرا می‌کند.

گرفتن رابط وای‌فای گام به گام در دفتر ثبت نوشته می‌شود. دنباله اصلی و وارونه‌های آن روی دستگاه هدف اجرا شده و در `PROVENANCE.md` زیر عنوان "The release sequence has been run on the target" ثبت شده است. چهار فرمان اجرا شدند و وارونه‌ها هشت ثانیه بعد دستگاه را با نشانی خودش به شبکه خودش برگرداندند.

یک تغییر عمداً وارونه ندارد و `TestPlan_InvariantsHoldOnEveryModelledMachine` تأکید می‌کند که تنها مورد است: روشن کردن رابط هات‌اسپات. خاموش کردن رادیو هنگام خروج بدتر از روشن گذاشتن آن است، چون ممکن است وای‌فای خود دستگاه، و پنلی که کاربر در حال خواندن آن است، روی همان رادیو باشد.

سناریوها: "turning the switch off returns every change the box made"، "a
teardown replayed from the journal of a killed process undoes the same changes"،
"a box killed halfway through cleans up before it does anything else". آزمون‌ها:
`TestJournal_RecordsInverseBeforeTheChange`،
`TestTeardown_ReplaysInExactReverseOrder`،
`TestRecover_UndoesAJournalLeftByAKilledProcess`،
`TestTheTakeoverReleasesTheInterfaceItSaysItWillRelease`.

اگر اجرای یک وارونه شکست بخورد، وارونه خود دیوار آتش اجرا نمی‌شود و **نگه داشته** می‌شود. بنابراین دستگاهی که نتوانسته مسیرهایش را برگرداند، مسدودسازی خود را حفظ می‌کند. آزمون:
`TestTheFirewallIsNotRemovedWhenAnEarlierInverseFailed`.

<a id="the-pasted-config-never-reaches-a-screen-a-log-or-a-readable-file"></a>
### کانفیگ پیست‌شده هرگز به صفحه، گزارش یا فایل خواندنی راه پیدا نمی‌کند

در همه خروجی‌های این روند، اطلاعات ورود پیست‌شده جست‌وجو می‌شود:

- همه خطاها و همه پیام‌هایی که به کاربر نشان داده می‌شود
- خط‌های گزارش کاسپین
- توصیف پنل از کانفیگ
- تنظیمات ذخیره‌شده، به شکلی که برای عیب‌یابی نمایش داده می‌شود
- قاعده‌های تولیدشده دیوار آتش
- تنظیمات تولیدشده DHCP و DNS
- گزارش خود موتور
- دفتر ثبت روی دیسک
- درخواستی که از پنل بدون دسترسی ویژه به سرویس ممتاز می‌رود

در هیچ‌یک از این‌ها وجود ندارد. وجود آن در دو جایی که باید باشد هم بررسی می‌شود، تا آزمون با گم شدن کانفیگ قبول نشود.

سناریوها: "the pasted credential never reaches a screen, a log or a readable
file"، "the hotspot password reaches the access point and nothing else". آزمون‌ها:
`TestPastedConfigNeverAppearsInAResponseOrALog`،
`TestFailedConfigPathsDoNotEchoTheInput`، `TestStartRequestRedactsItself`،
`TestNoCredentialReachesTheAdvancedView`،
`TestTheServerAddressNeverAppearsInADiagnosticLine`.

<a id="the-panel-asks-the-internet-for-nothing-on-its-own"></a>
### پنل به خودی خود چیزی از اینترنت نمی‌گیرد

همه شیوه‌نامه‌ها، اسکریپت‌ها و نشانه‌هایی که مرورگر بار می‌کند، با `go:embed` درون فایل اجرایی قرار داده شده‌اند. [`internal/panel/assets.go`](https://github.com/Iman/caspian/blob/main/internal/panel/assets.go) را ببینید. هیچ قلم وبی وجود ندارد: فهرست قلم‌های شیوه‌نامه فقط از قلم‌های سیستم است و قلم‌های دارای پشتیبانی فارسی اول آمده‌اند.

دلیل حریم خصوصی این است که یک منبع راه دور، نشانی هر کسی را که پنل را باز می‌کند به شخص ثالث می‌دهد. دلیل مهم‌تر در دسترس بودن است. پنل باید وقتی تونل قطع است هم باز شود، و درست همان زمان است که کسی به آن نیاز دارد.

دو سازوکار وجود دارد، نه یکی. `TestNoAssetReferencesAnExternalURL` و
`TestNoRenderedPageReferencesAnExternalURL` فایل‌های همراه و همه صفحه‌های ساخته‌شده را برای نشانی مطلق بررسی می‌کنند. `setSecurityHeaders` سرآیند `default-src 'none'` را می‌فرستد و همه منابع فهرست‌شده را روی `'self'` می‌گذارد. بنابراین مرورگر موردی را که از آزمون‌ها رد شده باشد هم نمی‌پذیرد. هیچ کلاینت HTTP خروجی در `internal/panel`، بیرون از آزمون‌های خودش، وجود ندارد.

تنها درخواستی که کاسپین برای گرفتن محتوا می‌فرستد، تازه‌سازی اشتراک است و کاربر خودش دکمه آن را می‌زند. این درخواست در بخش ممتاز اجرا می‌شود، نه در پنل. اگر موتور در حال کار نباشد، پیش از باز شدن هر سوکتی رد می‌شود. درخواست از ورودی SOCKS محلی خود موتور فرستاده می‌شود و نام میزبان به پروکسی سپرده می‌شود و در خود دستگاه ترجمه نمی‌شود. بنابراین نه داده‌ها و نه پرسش نام به ارائه‌دهنده اینترنت کاربر نمی‌رسد. هیچ زمان‌سنجی، تازه‌سازی هنگام راه‌اندازی یا تازه‌سازی هنگام برقرار شدن تونل وجود ندارد.

کانفیگ تولیدشده هیچ‌جا نام resolver گوگل را نمی‌آورد و از هیچ قاعده `geoip:` یا `geosite:` استفاده نمی‌کند. هر یک از این دو، دانلودی را به محصولی برمی‌گرداند که تمام نصب آن یک فایل اجرایی بررسی‌شده است. آزمون‌ها:
`TestNoGoogleAnywhereInGeneratedConfigs`،
`TestGoogleResolverIsRejectedAtTheSource`. سناریو: "the box needs no download
and asks no Google server anything".

<a id="privilege-is-split"></a>
### دسترسی‌ها جدا شده‌اند

`caspian serve --privileged` با دسترسی root اجرا می‌شود و مسیرها، دیوار آتش، نقطه دسترسی و موتور را در اختیار دارد. این بخش فهرست کوتاهی از عمل‌های نام‌دار را از راه یک سوکت unix می‌پذیرد و هرگز فرمانی ساخته‌شده از ورودی کاربر را نمی‌پذیرد. `caspian serve --panel`
با حساب بدون دسترسی ویژه `caspian` اجرا می‌شود و فقط رابط وب را در اختیار دارد و نه چیز دیگری. برای فهرست عمل‌ها و قالب پیام‌ها، [معماری](https://github.com/Iman/caspian/wiki/Architecture.fa) را ببینید.

رمز پنل با argon2id درهم‌سازی (hash) می‌شود. [`internal/state/password.go`](https://github.com/Iman/caspian/blob/main/internal/state/password.go) را ببینید. این رمز، رمزی محلی روی دستگاه کاسپین است. هیچ حساب کاربری در جای دیگری وجود ندارد.

<a id="the-clock-is-checked-before-anything-handshakes"></a>
### ساعت پیش از هر دست‌دهی بررسی می‌شود

Raspberry Pi ساعت باتری‌دار ندارد و دو سازوکار جداگانه به ساعت سیستم وابسته‌اند. REALITY آن را در دست‌دهی می‌نویسد، و اینکه xray-core کدام کانفیگ‌ها را **می‌پذیرد** به تاریخ بستگی دارد. بنابراین دستگاهی که ساعتش نادرست باشد فقط در اتصال ناکام نمی‌ماند. کانفیگی را می‌پذیرد که همان فایل اجرایی پس از درست شدن ساعت رد می‌کند.

این بررسی پیش از اعتبارسنجی و پیش از هر اقدامی انجام می‌شود.
[`internal/privsvc/clock.go`](https://github.com/Iman/caspian/blob/main/internal/privsvc/clock.go) را ببینید که از `Service.Start` به عنوان گام 1 در `applyLocked` فراخوانی می‌شود. این بررسی خطای جداگانه‌ای می‌دهد تا پنل کانفیگ کاربر را مقصر نداند. آزمون: `TestClockFailureIsNotBlamedOnTheConfig`.

<a id="three-config-failures-are-told-apart"></a>
### سه نوع خطای کانفیگ از هم جدا می‌شوند

«لینک خوانده نشد»، «خوانده شد ولی به همان شکل قابل استفاده نیست» و «لینک درست بود ولی سرور پاسخ نداد» سه اقدام متفاوت از کاربر می‌خواهند و سومی از همه رایج‌تر است. اگر اول کانفیگ مقصر دانسته شود، کاربر کانفیگی را دور می‌اندازد که هرگز خراب نبوده است. پیش از خواندن متن پیست‌شده، هیچ چیز روی دستگاه دست نمی‌خورد. سناریوها: "text that is not a link
at all is refused before anything is touched"، "a link the engine will not
accept is told apart from one that would not parse"، "a link whose server never
answers is not blamed on the link".

<a id="what-it-does-not-guarantee"></a>
## آنچه تضمین نمی‌شود

این فهرست را با دقت بخوانید.

<a id="dns-over-https-on-port-443-is-carried-not-blocked-and-nothing-here-can-see-it"></a>
### DNS روی HTTPS در درگاه 443 منتقل می‌شود و مسدود نمی‌شود، و هیچ بخشی از کاسپین نمی‌تواند آن را ببیند

DNS دستگاه‌ها در درگاه 53، با هر دو پروتکل، فقط مجاز نمی‌شود بلکه به همین دستگاه کاسپین هدایت می‌شود. بنابراین دستگاهی که resolver ثابتی در خود دارد، همین‌جا پاسخ می‌گیرد و اجازه ندارد به resolver تعیین‌شده خود برسد. DNS روی TLS در درگاه 853 با TCP reset رد می‌شود تا دستگاه به درگاه هدایت‌شده برگردد. DNS روی QUIC در درگاه 853 دور ریخته می‌شود.

DNS روی HTTPS در درگاه 443 از دیگر ترافیک HTTPS قابل تشخیص نیست و مانند هر ترافیک دیگری از تونل می‌گذرد. دستگاهی که از آن استفاده می‌کند درون تونل است و نشت ندارد. ولی این ترافیک دیده نمی‌شود. هیچ بخشی از این پروژه، و هیچ بخشی از سامانه آزمون سخت‌افزاری، نمی‌تواند آن را مشاهده کند. این محدودیت طراحی است. این موضوع در خود مجموعه قاعده تولیدشده، در [`docs/BEHAVIOUR.md`](https://github.com/Iman/caspian/blob/main/docs/BEHAVIOUR.md) و در خروجی چاپی آزمون نشت DNS هم نوشته شده است، نه فقط در اینجا.

<a id="ipv6-is-blocked-and-the-ipv6-path-is-not-finished"></a>
### IPv6 مسدود است و مسیر IPv6 کامل نشده است

تونل IPv6 وجود ندارد. دستگاهی که مسیر IPv6 کارا داشته باشد آن را بر IPv4 ترجیح می‌دهد و تونل را کامل دور می‌زند. بنابراین سیاست پیش‌فرض، مسدود کردن است. چهار چیز این را برقرار نگه می‌دارد. `IPv6Block` پیش‌فرض `netcfg.DefaultOptions` است. دستگاه کاسپین IPv6 را عبور نمی‌دهد. دیوار آتش، IPv6 عبوری روی هات‌اسپات را در هر دو جهت دور می‌ریزد. و اعلان‌های مسیریاب (router advertisement) به سمت هات‌اسپات دور ریخته می‌شوند، تا دستگاه‌ها نتوانند برای خود نشانی بسازند. سناریو: "clients are never offered the
IPv6 the tunnel cannot carry".

گزینه `IPv6Forward` وجود دارد و توضیح خودش می‌گوید آن را تنظیم نکنید. نشان داده نشده است که ورودی TUN موتور روی دستگاه هدف IPv6 را منتقل می‌کند. این گزینه همچنین عمداً هیچ قاعده مجازی به زنجیره forward اضافه نمی‌کند: قاعده‌های مجاز IPv4 زیرشبکه هات‌اسپات را در هر دو جهت نام می‌برند، هیچ پیشوند v6 در طرح وجود ندارد که بتوان نام برد، و قاعده‌ای که فقط نام دو رابط را تطبیق دهد، هر نشانی مبدأیی را که دستگاه بنویسد می‌پذیرد. `TestRuleset_NoUnconstrainedIPv6AcceptInForward`
این مرز را نگه می‌دارد.

**«مسدود» درباره مسیریابی است، نه DNS، و این تفاوت مهم است.** پرسش AAAA از دستگاه متصل حذف نمی‌شود و پاسخ خالی هم نمی‌گیرد. به موتور می‌رود، از تونل می‌گذرد و با رکوردهای AAAA واقعی برمی‌گردد، چون سند موتور `UseIP` می‌خواهد و dnsmasq گزینه `filter-AAAA` را تنظیم نمی‌کند. بنابراین دستگاه نشانی‌های IPv6 را یاد می‌گیرد که راهی برای رسیدن به آن‌ها ندارد و به IPv4 برمی‌گردد.

تا وقتی هیچ چیز نتواند به دستگاهی نشانی v6 بدهد، این کار بی‌ضرر است. اگر روزی چیزی بتواند، این نخستین موردی است که دیگر بی‌ضرر نیست، چون دستگاه دارای مسیر v6 کارا پاسخ AAAA را ترجیح می‌دهد و از مسیری خارج می‌شود که این دستگاه کاسپین آن را منتقل نمی‌کند. این موضوع اینجا نوشته شده است تا غافلگیرکننده نباشد، و
`TestAAAAQueriesAreAnsweredAndNotSuppressed` هر دو نیمه آن را ثابت نگه می‌دارد تا تغییرش یک تصمیم آگاهانه باشد.

**سامانه آزمون سخت‌افزاری به هیچ وجه نمی‌تواند IPv6 را ارزیابی کند، پس هیچ نتیجه IPv6 از آن معنایی ندارد.** [`test/hardware/README.md`](https://github.com/Iman/caspian/blob/main/test/hardware/README.md) زیر عنوان "What this vantage cannot
grade: IPv6" ثبت کرده است که گوشی فقط نشانی link-local دارد، که خروجی
`ip -6 route show default` روی گوشی و روی Pi خالی است و که اتصال به یک نشانی عددی IPv6 پاسخ "Network is unreachable" می‌دهد. روی آن شبکه محلی اصلاً IPv6 وجود ندارد. بنابراین آزمون نشت IPv6 در آنجا بدون هیچ کاری از سوی کاسپین قبول می‌شود. همه نتایج سخت‌افزاری این پروژه نتایج IPv4 هستند. هر کس این برنامه را روی شبکه‌ای با IPv6 کارا اجرا می‌کند، باید آن را پرسشی تازه بداند، نه موردی پوشش‌داده‌شده، و باید انتظار داشته باشد که آزمون را خودش بنویسد، نه اینکه آزمونی را فقط فعال کند.

<a id="the-boxs-own-traffic-is-outside-the-fail-closed-promise-by-design"></a>
### ترافیک خود دستگاه کاسپین، طبق طراحی، بیرون از تعهد توقف ترافیک است

این تعهد درباره **ترافیک عبوری دستگاه‌ها** است. اتصال خود دستگاه کاسپین به سرور شما باید مستقیم به رابط اینترنت برسد، وگرنه هیچ تونلی در کار نیست. به همین دلیل بخش 7 سند [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md) ترافیک خود دستگاه را بیرون از تضمین قرار می‌دهد.

کلید قطع زنجیره output این دامنه را کوچک‌تر می‌کند ولی آن را نمی‌بندد. مجموعه قاعده تولیدشده، باقی‌مانده را در سرآیند خود بیان می‌کند. DNS یک رخنه است: هر چیزی روی دستگاه کاسپین همچنان می‌تواند در درگاه 53 به شبکه برسد، و نام میزبان سرور پیش از وجود تونل، بدون رمزگذاری روی شبکه محلی ترجمه می‌شود. هیچ‌کدام نشت ترافیک دستگاه‌ها نیست و کلید قطع هیچ‌کدام را بدتر نمی‌کند.

سیاست زنجیره input برابر `accept` است. این نیز طبق طراحی است و در مجموعه قاعده نوشته شده است. نسخه‌ای پیشین آن را `drop` گذاشته بود و `PROVENANCE.md` ثبت کرده است که هنگام اندازه‌گیری روی دستگاه هدف چه شد. همه اتصال‌های ورودی تازه رد شدند و SSH دیگر پاسخ نداد، در حالی که نشست از پیش باز کار می‌کرد. روی دستگاه بدون نمایشگر، این وضعیت از خرابی کامل قابل تشخیص نیست. تنها جایی که زنجیره input محدودیتی اعمال می‌کند سمت هات‌اسپات است: دستگاه متصل به DHCP، DNS، پنل و ICMP echo دسترسی دارد و به هیچ چیز دیگری روی دستگاه کاسپین دسترسی ندارد.

<a id="client-isolation-is-a-rule-not-a-measurement"></a>
### جداسازی دستگاه‌ها از هم یک قاعده است، نه یک اندازه‌گیری

مجموعه قاعده‌ها شامل `iifname "wlan0" oifname "wlan0" drop` است. وجود این قاعده بررسی می‌شود. کار کردن آن بررسی نمی‌شود.

<a id="nothing-in-this-repository-captures-an-exit-ip"></a>
### هیچ بخشی از این مخزن IP خروجی را ثبت نمی‌کند

`test/tunnel` داده واقعی را از یک سرور واقعی xray-core عبور می‌دهد و همه چیز آن روی loopback است. بنابراین IP خروجی ثبت نمی‌کند و نمی‌تواند. `test/bdd` نه شبکه دارد، نه رادیو، نه root و نه دستگاه تونل. موتور واقعی را درون همان فرایند و با بارکننده واقعی کانفیگ اجرا می‌کند. پس عبارت «موتور این کانفیگ را پذیرفت و شروع شد» همان معنای خود را دارد، ولی ورودی تونل خاموش است.

بنابراین هیچ چیز در این مخزن معیار خود پروژه برای «کارا» خواندن چیزی را برآورده نمی‌کند. [`docs/BEHAVIOUR.md`](https://github.com/Iman/caspian/blob/main/docs/BEHAVIOUR.md) با بخشی به نام "What this suite
does not prove" پایان می‌یابد که موارد باقی‌مانده را فهرست می‌کند. آن را جزئی از مجموعه آزمون بدانید.

<a id="nothing-re-checks-the-firewall-once-it-is-loaded"></a>
### پس از بار شدن دیوار آتش، هیچ چیز آن را دوباره بررسی نمی‌کند

[نقص D1](https://github.com/Iman/caspian/wiki/Troubleshooting.fa) را ببینید. اگر چیزی هنگام کار کاسپین جدول قاعده‌ها را پاک کند، دستگاه به عبور دادن ترافیک ادامه می‌دهد، پنل همچنان «متصل» نشان می‌دهد و هیچ چیز متوجه نمی‌شود.

<a id="nothing-watches-the-uplink"></a>
### هیچ چیز رابط اینترنت را زیر نظر ندارد

جابه‌جا شدن اینترنت، مثلاً به دلیل کشیده شدن کابل یا تمدید متفاوت نشانی (lease)، تغییری است که هیچ چیز به خاطر آن با صدای بلند خطا نمی‌دهد. مسیر ثابت به سرور همچنان وجود دارد و به نشانی‌ای اشاره می‌کند که دیگر راه خروج نیست. دستگاه متوجه نمی‌شود و تونل متوقف می‌ماند تا کسی دوباره کلید را بزند.

هزینه این وضع از دست رفتن دسترسی است، نه حریم خصوصی. ترافیک دستگاه‌ها در تمام این مدت مسدود می‌ماند، چون سیاست forward برابر drop است و هر قاعده پذیرش آن تونل را نام می‌برد. `netcfg.WatchUplink` و `Plan.RederiveForUplink` وجود دارند و کار می‌کنند، ولی هیچ کد منتشرشده‌ای آن‌ها را فراخوانی نمی‌کند. `TestNothingInTheApplianceWatchesTheUplink` مانع می‌شود که جمله مخالف این دوباره به مستندات برگردد. آن جمله تا 2026-08-30 در مستندات بود.

<a id="mode-b-has-never-been-run-on-real-hardware"></a>
### حالت B هرگز روی سخت‌افزار واقعی اجرا نشده است

همه داده‌های نمونه حالت B دست‌نوشته‌اند. `PROVENANCE.md` ثبت کرده است که دستگاه هدف یک رادیو دارد و آداپتور USB ندارد. بنابراین چیدمانی که این محصول برای آن به مردم می‌گوید آداپتور بخرند، در برابر داده‌هایی اثبات شده است که کسی آن‌ها را اندازه نگرفته است.

[معماری](https://github.com/Iman/caspian/wiki/Architecture.fa) | [پنل و تنظیمات](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) | [عیب‌یابی](https://github.com/Iman/caspian/wiki/Troubleshooting.fa)

<!-- SNI upstream credits -->

منابع جعل SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0)، همراه با WinDivert (LGPL-3.0) در Windows x64.
[مجوزهای اشخاص ثالث، نسخه‌های منبع و قدردانی](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>

<!-- English-source-sha256: 30eb02c2cdc9096e40f363cc35e888fc7ec7f3dbf1391cc06f8d2ed4d425dbe4 -->
