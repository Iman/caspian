<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Development-and-Testing) | [فارسی](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) | [Русский](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru) | [中文](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh) | [العربية](https://github.com/Iman/caspian/wiki/Development-and-Testing.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Development-and-Testing.tr) | [اردو](https://github.com/Iman/caspian/wiki/Development-and-Testing.ur)

</div>

<div dir="rtl" align="right">

<a id="development-and-testing"></a>
# توسعه و آزمون

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این راهنما از README پیشین گرفته شده است. اندازه‌گیری‌ها تاریخ اصلی خود را دارند. جابه‌جایی مستندات به معنی اجرای آزمون تازه نیست.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="running-it"></a>
## اجرای برنامه

فایل اجرایی را بسازید و آن را به نصب‌کننده بدهید. این روش به انتشار رسمی نیاز ندارد. نصب‌کننده آن را هم برای نصب واقعی و هم برای اجرای آزمایشی (dry run) می‌پذیرد:

<div dir="ltr" align="left">

    go build -o /tmp/caspian-linux-arm64 ./cmd/caspian
    sha256sum /tmp/caspian-linux-arm64 | sed 's|/tmp/||' > /tmp/SHA256SUMS

    env CASPIAN_LOCAL_BINARY=/tmp/caspian-linux-arm64 \
        CASPIAN_LOCAL_CHECKSUMS=/tmp/SHA256SUMS \
        bash install.sh --dry-run --yes

</div>

برای نصب واقعی، `--dry-run` را حذف کنید. بدون `CASPIAN_LOCAL_CHECKSUMS`، نصب‌کننده با همین تعبیر هشدار می‌دهد که فایل اجرایی تأییدنشده (unverified) نصب می‌کند.
[`docs/INSTALL.md`](https://github.com/Iman/caspian/blob/main/docs/INSTALL.md) دستورالعمل کامل است. در آن یک ابزار `uname` ساختگی هم هست تا بتوانید حالت‌های رد نصب را روی دستگاهی که نمی‌توان روی آن نصب کرد بررسی کنید.

فایل اجرایی چهار زیرفرمان دارد:

<div dir="ltr" align="left">

    caspian serve --privileged     root: routes, firewall, access point, engine
    caspian serve --panel          the caspian user: the web panel, nothing privileged
    caspian check                  report what this box looks like; changes nothing
    caspian version

</div>

عمداً هیچ زیرفرمانی برای اعمال کانفیگ یا کار با کلید روشن و خاموش وجود ندارد.
خود خط فرمان این را می‌گوید: "After the installer has run, everything a person does
happens in the panel."

[`uninstall.sh`](https://github.com/Iman/caspian/blob/main/uninstall.sh) واحدهای سرویس، فایل اجرایی و پوشه‌ها را حذف می‌کند و دفتر ثبت تغییرات شبکه (journal) را دوباره اجرا می‌کند تا دستگاه به حالتی که بود برگردد. پیش از تکیه بر آن، [نقص D5](https://github.com/Iman/caspian/wiki/Troubleshooting.fa) را بخوانید.

اگر فرایند دیگری یک پورت آزمون تونل را بگیرد، شنونده با پورت تازه‌ای روی loopback دوباره تلاش می‌کند. راه‌اندازی حداکثر پنج بار تلاش می‌کند. خطاهای دیگر راه‌اندازی بلافاصله شکست محسوب می‌شوند. [آزمون‌های رگرسیون](https://github.com/Iman/caspian/blob/main/test/tunnel/ports_test.go) این موارد را پوشش می‌دهند: تداخل پورت کلاینت و سرور، ترافیک پس از بازیابی، محدودیت تعداد تلاش، خطاهای دیگر و تشخیص خطای bind در Windows.

آزمون‌ها را با `go test -count=1 -race ./test/tunnel` اجرا کنید.

<a id="the-rules-this-project-holds-itself-to"></a>
## قاعده‌هایی که این پروژه خود را به آن‌ها پایبند می‌داند

این‌ها آرزو نیستند. هر قاعده سازوکاری دارد و آن سازوکار نام برده شده است.

**هیچ چیزی بدون ثبت IP خروجی از ترافیک واقعی «کارا» خوانده نمی‌شود.**
[`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md)، بخش 6. برقرار شدن اتصال نتیجه نیست. وقتی IP خروجی ثبت نشده باشد، سامانه آزمون سخت‌افزاری نتیجه را UNPROVEN می‌دهد، نه PASS، و با کد 1 خارج می‌شود.

**جمله‌ای نادرست که با اطمینان گفته شود، بدتر از نبودن جمله است.** خواننده‌ای که بشنود موضوعی درست مدیریت می‌شود، نتیجه می‌گیرد چیزی برای بررسی نمانده است. بنابراین هر اصلاح، یک آزمون به جا می‌گذارد و نه فقط جمله‌ای بهتر. `TestNothingInTheApplianceWatchesTheUplink` وجود دارد، چون دو سند زمانی ادعا کرده بودند که دستگاه کاسپین رابط اینترنت خود را زیر نظر دارد و با تغییر آن دیوار آتش را دوباره بار می‌کند.

**اینکه فرایندی شروع شده است، دلیل کار کردن آن نیست.** رابط هات‌اسپات پیش از اینکه چیزی به آن متصل (bind) شود از هسته بازخوانی می‌شود. نقطه دسترسی (access point) نیز پیش از اینکه سرویس خود را در حال اجرا اعلام کند بازخوانی می‌شود. هر دو بازخوانی پس از رویدادی اندازه‌گیری‌شده اضافه شدند که در آن همه فرمان‌ها موفقیت گزارش کرده بودند.

**شکست هر سناریو دیده شده است.** `TestEveryScenarioCanFail` در هر رفتار یک نقص نام‌دار وارد می‌کند و لازم می‌داند آزمون شکست بخورد. آزمونی که کسی شکستش را ندیده باشد، چراغ سبزی است که به هیچ جا وصل نیست.

**منشأ هر داده نمونه آزمون در نام فایل آن است.** `capture-pi5-` خروجی بایت‌به‌بایت یک فرمان واقعی روی دستگاه هدف است، `scenario-` دستگاهی است که کسی آن را اندازه نگرفته است و `golden-` خروجی خود این پروژه است. آزمونی که فایل `capture-pi5-` را می‌خواند، درباره دستگاه هدف ادعا می‌کند. آزمونی که فایل `scenario-` را می‌خواند چنین ادعایی ندارد.

**اطلاعات ورودی که در یک commit بیاید، برای همیشه می‌ماند.** `test/goldenscan` همه داده‌های نمونه ثبت‌شده را برای نشانه‌های ثبت‌شده (sentinel) و شکل‌های اطلاعات ورود بررسی می‌کند. نام فایل‌ها را هم مانند محتوای آن‌ها بررسی می‌کند. دیده شده است که راز کاشته‌شده از هر نوعی که می‌شناسد را پیدا می‌کند.

**کف‌های پوشش آزمون فقط رو به بالا حرکت می‌کنند.** هر عدد در [`scripts/gate.sh`](https://github.com/Iman/caspian/blob/main/scripts/gate.sh) مقداری است که برای یک بسته پس از کاری که آن را وارد کرده اندازه‌گیری شده است، نه هدفی که کسی آرزو کرده باشد. بسته‌ای که ردیف ندارد بررسی نمی‌شود و نبود ردیف یعنی «هنوز کفی توافق نشده است»، نه «این بسته پوشش دارد».

**بخش ممتاز به هیچ‌چیز که فراخوان می‌فرستد اعتماد نمی‌کند.** هر فیلد هر درخواست با آنچه همین دستگاه خودش تشخیص داده است مقایسه می‌شود. پاسخ رد، یک کد خطا از مجموعه‌ای بسته است؛ هرگز یک جمله و هرگز مقداری که فراخوان فرستاده است نیست.

**دستگاه کاسپین از اینترنت چیزی نمی‌خواهد که شما نخواسته باشید.** نه تله‌متری دارد، نه تماس با سازنده، نه ارسال گزارش خرابی، نه قلم وب، نه فایل داده جغرافیایی و نه resolver گوگل در هیچ پیش‌فرضی.

[معماری](https://github.com/Iman/caspian/wiki/Architecture.fa) | [پنل و تنظیمات](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) | [عیب‌یابی](https://github.com/Iman/caspian/wiki/Troubleshooting.fa)

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>

<!-- English-source-sha256: d62d998eec33b27840ada6481069b381c06ac5bc739a8302523d58278f5885c9 -->
