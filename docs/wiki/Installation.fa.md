<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Installation) | [فارسی](https://github.com/Iman/caspian/wiki/Installation.fa) | [Русский](https://github.com/Iman/caspian/wiki/Installation.ru) | [中文](https://github.com/Iman/caspian/wiki/Installation.zh) | [العربية](https://github.com/Iman/caspian/wiki/Installation.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Installation.tr) | [اردو](https://github.com/Iman/caspian/wiki/Installation.ur)

</div>

<div dir="rtl" align="right">

<a id="installation"></a>
# نصب

[برای دیدن نمودارهای اتصال، شروع کار با کابل، راه‌اندازی دوباره سرویس‌ها و خطاهای رایج، راهنمای عیب‌یابی کاربران خانگی را بخوانید.](https://github.com/Iman/caspian/wiki/Troubleshooting.fa)

پردازنده و حافظه: حداقل RAM، تعداد هسته پردازنده و سرعت پردازنده برای کاسپین هنوز اندازه‌گیری نشده است. مصرف منابع به حجم ترافیک، پروتکل پروکسی و تعداد اتصال‌های هم‌زمان بستگی دارد. پیش از اعلام حداقل نیازمندی‌ها، باید مصرف در حالت بیکار و زیر بار اندازه‌گیری شود.

فایل‌های آماده لینوکس برای پردازنده‌های x86-64، ARM64 و ARMv6/ARMv7 ساخته شده‌اند. سازگاری با پردازنده به تنهایی نشان نمی‌دهد که سرعت کافی باشد.

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

> این مطلب قبلاً بخشی از README بود. تاریخ اندازه‌گیری‌ها همان تاریخ اصلی است. با این جابه‌جایی آزمون تازه‌ای انجام نشده است.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="installing"></a>
## روش نصب

ابتدا سیستم‌عامل خود را انتخاب کنید. Windows و macOS نصب‌کننده گرافیکی دارند.
در Linux و Raspberry Pi می‌توانید نصب خودکار انجام دهید، می‌توانید پیش از نصب اسکریپت را بررسی کنید،
یا برنامه را از کد منبع بسازید.

<a id="windows-10-and-11"></a>
### Windows 10 و 11

برنامه نصب، همه چیزهایی را که کاسپین لازم دارد نصب می‌کند. به PowerShell، Go یا <span dir="ltr">.NET SDK</span> نیاز ندارید.

<a id="what-you-need"></a>
#### چه چیزهایی لازم دارید

- کامپیوتری با Windows 10 نسخه 2004 (ساخت 19041) یا تازه‌تر، یا Windows 11، با پردازنده x64 یا ARM64.
  نصب‌کننده روی نسخه‌های قدیمی‌تر از Windows 10 نسخه 1607 نصب نمی‌شود. نسخه 1607 نخستین نسخه‌ای است
  که Mobile Hotspot دارد. در نسخه‌های 1607 تا 1909، کاسپین نصب می‌شود و پنل باز می‌شود، اما اتصال
  انجام نمی‌شود و پیامی با ذکر شماره نسخه دلیلش را می‌گوید. این نسخه‌ها راهی برای فرستادن درخواست‌های نام (DNS)
  از داخل تونل ندارند. کاسپین حاضر نیست طوری کار کند که نام سایت‌ها نشت کند یا پیدا نشود.
- یک حساب مدیر (Administrator) روی همان کامپیوتر.
- آداپتور وای‌فایی که از Windows Mobile Hotspot پشتیبانی کند.
- اتصال اینترنت.
- یک لینک پروکسی یا کانفیگ پشتیبانی‌شده.

<a id="choose-the-correct-download"></a>
#### فایل درست را دانلود کنید

بیشتر کامپیوترهای Intel و AMD از نصب‌کننده x64 استفاده می‌کنند:

- `CaspianSetup-0.3.1-windows-x64.exe`

کامپیوترهای Windows با پردازنده Snapdragon یا پردازنده ARM دیگر از نصب‌کننده ARM64 استفاده می‌کنند:

- `CaspianSetup-0.3.1-windows-arm64.exe`

اگر نوع کامپیوتر خود را نمی‌دانید، **Settings** را باز کنید. **System** و سپس **About** را انتخاب کنید.
خط **System type** را بخوانید.

<a id="install-caspian"></a>
#### کاسپین را نصب کنید

1. [صفحه نسخه‌های کاسپین](https://github.com/Iman/caspian/releases/latest) را باز کنید.
2. زیر تازه‌ترین نسخه، **Assets** را باز کنید.
3. نصب‌کننده مناسب Windows را دانلود کنید.
4. روی فایل دانلودشده دو بار کلیک کنید.
5. اگر پنجره SmartScreen باز شد، **More info** را انتخاب کنید.
6. مطمئن شوید هشدار ناشر، نام همان فایلی را نشان می‌دهد که دانلود کرده‌اید.
7. **Run anyway** را انتخاب کنید.
8. وقتی Windows دسترسی مدیر می‌خواهد، **Yes** را انتخاب کنید.
9. صفحه پروانه را بخوانید و ادامه دهید.
10. برای پنل وب کاسپین یک رمز انتخاب کنید.
11. همان رمز را دوباره تایپ کنید.
12. این رمز را در جای امنی نگه دارید.

برنامه نصب دو گزینه اختیاری هم نشان می‌دهد:

- **Create a desktop shortcut** (ساخت میانبر روی دسکتاپ)
- **Start Caspian Control when I sign in** (اجرای Caspian Control هنگام ورود به ویندوز)

هر دو گزینه در ابتدا خاموش هستند. برنامه نصب همیشه یک میانبر **Caspian Control** در منوی Start ویندوز
می‌سازد. وقتی نصب تمام شد، گزینه **Open Caspian Control** را روشن نگه دارید و **Finish** را بزنید.

تا وقتی نصب‌کننده گواهی امضای کد نداشته باشد، Windows ممکن است هشدار **Unknown publisher** نشان دهد.
پیش از ادامه، مطمئن شوید فایل را از صفحه رسمی نسخه‌های کاسپین گرفته‌اید.

![Caspian Control در Windows](https://github.com/Iman/caspian/blob/main/docs/images/caspian-control-windows.png)

<a id="silent-installation-for-administrators"></a>
#### نصب بی‌صدا برای مدیران سیستم

این دستور را با دسترسی مدیر و در پوشه‌ای که فایل نصب‌کننده در آن است اجرا کنید. در کامپیوتر ARM64 از نام فایل ARM64 استفاده کنید.

<div dir="ltr" align="left">

```powershell
.\CaspianSetup-0.3.1-windows-x64.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
```

</div>

برنامه نصب هیچ پرسشی نمی‌کند. در نصب تازه، رمزی برای پنل ساخته می‌شود که کسی آن را نمی‌بیند و Caspian Control در نخستین باز شدن پیشنهاد می‌کند رمز تازه‌ای ساخته شود. با اجرای `caspian reset-password` به عنوان مدیر هم می‌توانید رمز بسازید. به‌روزرسانی‌ای که تنظیمات ذخیره‌شده را نگه می‌دارد، رمز پنل را هم نگه می‌دارد. کد خروج 20 یعنی سرویس‌ها راه‌اندازی نشدند.

<a id="the-two-caspian-windows"></a>
#### دو پنجره کاسپین

کاسپین در Windows دو صفحه کنترل جداگانه دارد.

| صفحه | کجا باز می‌شود | چه چیزی را کنترل می‌کند |
|---|---|---|
| **Caspian Control** | یک برنامه کوچک Windows و آیکون کنار ساعت | سرویس‌های پس‌زمینه کاسپین را شروع، متوقف یا دوباره راه‌اندازی می‌کند |
| **Caspian web panel** (پنل وب) | مرورگر شما، در آدرس `http://127.0.0.1:8088/` | نام وای‌فای، رمز وای‌فای، باند فرکانس و اتصال پروکسی را تنظیم می‌کند |

ابتدا از **Caspian Control** استفاده کنید. صبر کنید تا **Ready** (آماده) شود و سپس **Open panel** را بزنید.
پنل وب صفحه دوم است. هات‌اسپات و تونل را از پنل وب روشن کنید.

**Ready** در Caspian Control فقط یعنی دو سرویس پس‌زمینه پاسخ می‌دهند. به معنی وصل بودن تونل پروکسی نیست.
وقتی هات‌اسپات و تونل آماده باشند، پنل وب سبز می‌شود.

<a id="first-start"></a>
#### نخستین اجرا

1. **Caspian Control** را از منوی Start ویندوز یا از دسکتاپ باز کنید.
2. وقتی Windows دسترسی مدیر می‌خواهد، **Yes** را انتخاب کنید.
3. **Start all** را بزنید.
4. صبر کنید تا روی کارت بزرگ **Ready** نوشته شود.
5. **Open panel** را بزنید.
6. رمز پنل را که هنگام نصب انتخاب کرده‌اید تایپ کنید.
7. **ورود** را بزنید.
8. برای شبکه وای‌فای تازه یک نام بنویسید.
9. یک رمز وای‌فای با دست‌کم 8 کاراکتر بنویسید.
10. برای پشتیبانی بهتر از دستگاه‌های قدیمی، باند **2.4 GHz** را نگه دارید.
11. لینک پروکسی یا کانفیگ خود را پیست کنید.
12. کلید را بزنید تا کاسپین روشن شود.
13. صبر کنید تا وضعیت پنل وب سبز شود.
14. گوشی یا دستگاه دیگر خود را به شبکه وای‌فای تازه وصل کنید.
15. برای آزمایش اتصال، روی همان دستگاه یک وب‌سایت باز کنید.

پنل دستگاه‌های متصل را نشان می‌دهد. Windows به این دستگاه‌ها آدرس‌هایی از محدوده `192.168.137.0/24`
می‌دهد. کاسپین ترافیک اینترنت آن‌ها را از تونل `xray0` می‌فرستد.

رمز پنل و رمز وای‌فای با هم فرق دارند. رمز پنل، پنل وب را باز می‌کند. رمز وای‌فای برای وصل کردن
گوشی و دستگاه‌های دیگر است.

<a id="what-the-caspian-control-buttons-do"></a>
#### دکمه‌های Caspian Control

| دکمه | نتیجه |
|---|---|
| **Start all** | هر دو سرویس پس‌زمینه کاسپین را شروع می‌کند |
| **Stop all** | هر دو سرویس را متوقف می‌کند و متوقف نگه می‌دارد |
| **Restart all** | هر دو سرویس را متوقف و دوباره شروع می‌کند |
| **Open panel** | پنل وب کاسپین را در مرورگر باز می‌کند |

وقتی پنجره برنامه را ببندید، برنامه در ناحیه اعلان Windows می‌ماند. ناحیه اعلان کنار ساعت است.
برای باز کردن دوباره برنامه، روی آیکون کاسپین دو بار کلیک کنید.

<a id="what-to-expect"></a>
#### انتظار چه چیزی را داشته باشید

Windows دسترسی مدیر می‌خواهد، چون کاسپین مسیرهای شبکه، دیوار آتش، Mobile Hotspot و آداپتور شبکه
Wintun را تغییر می‌دهد.

وقتی هات‌اسپات را متوقف یا دوباره راه‌اندازی می‌کنید، Windows اتصال دستگاه‌ها را قطع می‌کند.
صبر کنید تا پنل وب سبز شود و هر دستگاه را دوباره وصل کنید.

اگر Caspian Control **Ready** نشان می‌دهد ولی پنل وب قرمز است، پیام داخل پنل وب را بخوانید.
پنل وب هات‌اسپات و تونل پروکسی را بررسی می‌کند.

<a id="developer-requirements"></a>
#### نیازمندی‌های توسعه‌دهندگان

روش PowerShell که در ادامه آمده برای توسعه‌دهندگان است. این روش کاسپین را از همین مخزن کد می‌سازد
و سرویس‌های Windows را نصب می‌کند.

برای این روش، این موارد را هم لازم دارید:

- یک حساب مدیر.
- اتصال اینترنت فعال.
- آداپتور وای‌فایی که از Windows Mobile Hotspot پشتیبانی کند.
- [Git for Windows](https://git-scm.com/download/win).
- [Go 1.27 یا تازه‌تر](https://go.dev/dl/).
- [.NET 9 SDK](https://dotnet.microsoft.com/download/dotnet/9.0).

برنامه نصب و روش توسعه‌دهندگان، هر دو از Windows روی x64 و ARM64 پشتیبانی می‌کنند.

<a id="developer-install"></a>
#### نصب برای توسعه‌دهندگان

1. PowerShell را باز کنید.
2. این مخزن را کلون کنید.
3. به پوشه مخزن بروید.
4. نصب‌کننده Windows را اجرا کنید.

<div dir="ltr" align="left">

```powershell
git clone https://github.com/Iman/caspian.git
Set-Location caspian
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\packaging\windows\install.ps1
```

</div>

5. وقتی Windows دسترسی مدیر می‌خواهد، **Yes** را بزنید.
6. صبر کنید تا ساخت برنامه و نصب سرویس‌ها تمام شود.

نصب‌کننده این کارها را انجام می‌دهد:

- `caspian.exe` را برای همین کامپیوتر می‌سازد.
- برنامه کمکی Windows Mobile Hotspot را می‌سازد.
- برنامه کنار ساعت، `CaspianControl.exe`، را می‌سازد.
- اگر `wintun.dll` موجود نباشد، Wintun 0.14.1 را دانلود می‌کند.
- فایل فشرده Wintun را با مقدار ثابت SHA-256 آن مقایسه می‌کند.
- برنامه‌ها را در `C:\Program Files\Caspian` نصب می‌کند.
- سرویس‌های Windows با نام `caspian` و `caspian-panel` را می‌سازد.
- هر دو سرویس را طوری تنظیم می‌کند که خودکار شروع شوند.
- میانبر **Caspian Control** را روی دسکتاپ می‌سازد.
- تا 45 ثانیه منتظر پنل محلی می‌ماند.
- وقتی پنل پاسخ داد، Caspian Control را باز می‌کند.

برای نصب بدون باز شدن برنامه کنار ساعت، از `-NoOpen` استفاده کنید:

<div dir="ltr" align="left">

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\packaging\windows\install.ps1 -NoOpen
```

</div>

<a id="repair-or-update"></a>
#### تعمیر یا به‌روزرسانی

همان نصب‌کننده را دوباره اجرا کنید. نصب‌کننده سرویس‌ها را متوقف می‌کند، برنامه‌ها را جایگزین می‌کند،
وضعیت پنل را نگه می‌دارد و سرویس‌ها را دوباره شروع می‌کند.

<a id="uninstall"></a>
#### حذف نصب

PowerShell را با دسترسی مدیر در پوشه مخزن باز کنید. سپس این دستور را اجرا کنید:

<div dir="ltr" align="left">

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\packaging\windows\uninstall.ps1
```

</div>

برنامه حذف، سرویس‌های Windows و برنامه‌های نصب‌شده را پاک می‌کند. اگر می‌خواهید تنظیمات ذخیره‌شده
باقی بماند، پیش از اجرا اسکریپت را بخوانید.

<a id="macos-13-or-later"></a>
### macOS 13 یا تازه‌تر

فایل نصب macOS (disk image) برنامه **Caspian Control** و موتور کاسپین را دارد. به Terminal، Go،
Homebrew یا برنامه دیگری نیاز ندارید. یک حساب مدیر لازم دارید. اگر وای‌فای داخلی هات‌اسپات باشد،
اینترنت باید با کابل اترنت به Mac برسد.

<a id="choose-the-correct-download-1"></a>
#### فایل درست را دانلود کنید

- در Mac با پردازنده Intel از `Caspian-v0.3.1-macos-amd64.dmg` استفاده کنید.
- در Mac با پردازنده Apple Silicon (از M1 به بعد) از `Caspian-v0.3.1-macos-arm64.dmg` استفاده کنید.

اگر نمی‌دانید Mac شما Intel است یا Apple silicon، **Apple menu → About This Mac** را باز کنید.

<a id="install-and-approve-the-first-opening"></a>
#### نصب و اجازه دادن به نخستین اجرا

برنامه نسخه v0.3.1 امضای موقت (ad-hoc) دارد، اما هنوز با شناسه توسعه‌دهنده Apple امضا نشده و Apple
آن را تأیید (notarize) نکرده است. به همین دلیل Gatekeeper پیام **“Caspian” Not Opened** نشان می‌دهد
و می‌گوید Apple نتوانسته بررسی کند که برنامه بدافزار نیست. این پیام به معنی خراب شدن برنامه نیست.
فقط وقتی از این هشدار بگذرید که فایل را از صفحه رسمی نسخه‌های کاسپین دانلود کرده باشید.

1. [تازه‌ترین نسخه کاسپین](https://github.com/Iman/caspian/releases/latest) را باز کنید
   و **Assets** را باز کنید.
2. فایل DMG مناسب پردازنده Mac خود را دانلود و باز کنید.
3. `Caspian.app` را به پوشه **Applications** بکشید.
4. برنامه داخل پوشه **Applications** را یک بار باز کنید.
5. وقتی Gatekeeper جلوی آن را گرفت، **Done** را بزنید.
6. **Apple menu → System Settings → Privacy & Security** را باز کنید.
7. به بخش **Security** بروید و کنار Caspian دکمه **Open Anyway** را بزنید. این دکمه حدود یک ساعت
   پس از آن تلاش ناموفق برای باز کردن برنامه در دسترس است.
8. رمز ورود Mac را وارد کنید، **OK** را بزنید و سپس **Open** را تأیید کنید.

macOS این برنامه را به عنوان استثنا ذخیره می‌کند. دفعه‌های بعد با دو بار کلیک باز می‌شود.
Apple همین روش را در
[Open an app by overriding security settings](https://support.apple.com/guide/mac-help/apple-cant-check-app-for-malicious-software-mchleab3a043/26/mac/26) توضیح داده است.

<a id="if-macos-still-blocks-the-background-service"></a>
#### اگر macOS هنوز جلوی سرویس پس‌زمینه را می‌گیرد

ممکن است پس از اجازه دادن به `Caspian.app`، فایل سرویس پس‌زمینه یعنی `/usr/local/bin/caspian`
همچنان نشانه قرنطینه (quarantine) داشته باشد. در این حالت، هشدار نام `caspian` را با حرف کوچک
می‌نویسد و پنجره کنترل ممکن است **Caspian needs attention** بنویسد.

**اگر هشدار نام یک Trojan را می‌برد یا از بدافزار خبر می‌دهد، دستور زیر را اجرا نکنید.**
نصب را متوقف کنید و متن دقیق هشدار، نام تشخیص، شماره نسخه و آدرس دانلود را در یک
[GitHub issue](https://github.com/Iman/caspian/issues) گزارش کنید. هشدار بدافزار باید بررسی شود.
امضا نداشتن نسخه، به تنهایی ثابت نمی‌کند که این تشخیص اشتباه است.
[توضیح Apple درباره هشدارهای امنیتی macOS](https://support.apple.com/en-ie/102445) را ببینید.

این راه جایگزین را فقط برای هشدار توسعه‌دهنده تأییدنشده (unverified developer) یا برنامه
notarize‌نشده به کار ببرید، آن هم پس از اینکه به فایل و منبع آن اطمینان دارید. نسخه را از صفحه
رسمی نسخه‌های کاسپین دانلود کنید و جمع وارسی (checksum) فایل DMG را با `SHA256SUMS` منتشرشده
مقایسه کنید. یکسان بودن آن نشان می‌دهد که فایل همان فایل منتشرشده است، نه اینکه امن است.

1. **Terminal** را باز کنید.
2. نشانه قرنطینه را از فایل سرویس پس‌زمینه بردارید:

   ```bash
   sudo xattr -d com.apple.quarantine /usr/local/bin/caspian
   ```

3. رمز ورود Mac را وارد کنید. Terminal هنگام تایپ، رمز را نشان نمی‌دهد.
4. در کاسپین، **Advanced options → Restart services** را انتخاب کنید.

این دستور فقط نشانه قرنطینه همان فایل را برمی‌دارد. فایل را بررسی، امضا یا notarize نمی‌کند.
اگر Terminal پیام `No such xattr` نشان داد، این نشانه از قبل وجود ندارد. اگر سرویس هنوز کار
نمی‌کند، خطا را گزارش کنید و حفاظت‌های امنیتی دیگر را برندارید.

<a id="let-caspian-set-itself-up-and-save-its-password"></a>
#### راه‌اندازی خودکار کاسپین و ذخیره رمز

1. **Caspian Control** را اجرا کنید. برنامه پیش از بررسی پنل، سرویس پس‌زمینه همراه خود را با
   سرویس نصب‌شده مقایسه می‌کند.
2. در نخستین اجرا، یا وقتی فایل DMG نسخه تازه‌ای دارد، راه‌اندازی خودکار شروع می‌شود. رمز مدیر را
   در پنجره مجوز macOS وارد کنید. اگر نسخه نصب‌شده همان باشد، رمزی خواسته نمی‌شود.
3. صبر کنید تا در پنجره کنترل **Caspian is ready** نوشته شود. اگر مجوز را لغو کنید، دکمه
   **Set up Caspian** یا **Update Caspian** می‌ماند تا دوباره تلاش کنید.
4. در نخستین نصب، **first-run panel password** (رمز اولیه پنل) را که در خروجی نشان داده می‌شود
   ذخیره کنید. دکمه **Copy panel password** فقط همین رمز را کپی می‌کند.
5. **Open panel** را بزنید و با رمز ذخیره‌شده پنل وارد شوید.
6. نام و رمز وای‌فای را وارد کنید، کانفیگ پروکسی را پیست کنید و سپس با کلید پنل، کاسپین را روشن کنید.

رمز ورود Mac، رمز پنل کاسپین و رمز وای‌فای سه رمز جداگانه هستند. اگر رمز پنل را گم کردید، در
Caspian Control گزینه **Reset password** را بزنید. این کار مجوز مدیر می‌خواهد، ولی تنظیمات ذخیره‌شده
پروکسی و هات‌اسپات باقی می‌ماند. با بستن پنجره کنترل، آیکون آن در نوار منو می‌ماند. برای باز کردن
دوباره، **Open Caspian Control** را از همان آیکون انتخاب کنید.

در macOS، بستن پنجره کنترل، کاسپین را در نوار منو نگه می‌دارد. گزینه
**Quit Caspian and stop services** هات‌اسپات و سرویس‌های پس‌زمینه را متوقف می‌کند.
اگر مجوز macOS لغو شود یا متوقف کردن ناموفق باشد، برنامه باز می‌ماند.
در اجرای بعدی، کاسپین سرویس‌های متوقف‌شده را یک بار، با مجوز مدیر، شروع می‌کند.

<a id="linux-and-raspberry-pi"></a>
### Linux و Raspberry Pi

<a id="automated-one-line"></a>
#### نصب خودکار با یک دستور

<div dir="ltr" align="left">

    sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh)"

</div>

نصب‌کننده نوع دستگاه را تشخیص می‌دهد و فایل مناسب را از تازه‌ترین نسخه دانلود می‌کند. اگر فایل
دانلودشده با جمع وارسی منتشرشده یکسان نباشد، نصب انجام نمی‌شود.

| `uname -m` | فایل | دستگاه معمول |
|---|---|---|
| `x86_64` | `caspian-linux-amd64` | لپ‌تاپ یا کامپیوتر کوچک (mini PC) |
| `aarch64` | `caspian-linux-arm64` | Raspberry Pi 3، 4 و 5 با سیستم 64 بیتی |
| `armv7l` | `caspian-linux-arm` | Raspberry Pi 2 و 3 با سیستم 32 بیتی |
| `armv6l` | `caspian-linux-arm` | Raspberry Pi 1، Zero و Zero W |

وقتی نصب‌کننده مطمئن نباشد، حدس نمی‌زند و نصب نمی‌کند. در این حالت‌ها نصب انجام نمی‌شود و
نصب‌کننده آنچه را پیدا کرده می‌گوید: سیستم Linux نیست، معماری پردازنده در جدول نیست، systemd
وجود ندارد، یا جمع وارسی یکسان نیست. `armv8l`، یعنی فضای کاربری 32 بیتی روی هسته 64 بیتی، عمداً
پشتیبانی نشده است. حدس زدن در این حالت باعث شد پروژه‌ای در گذشته کد ARMv7 را برای دستگاه‌های
ARMv6 منتشر کند و آن دستگاه‌ها در نخستین اجرا با خطای دستور نامعتبر (illegal instruction) از کار افتادند.

پیش از آنکه اسکریپت را مستقیم به پوسته (shell) بدهید، آن را بخوانید. برای چنین نرم‌افزاری این توصیه
تشریفاتی نیست و اسکریپت برای خوانده شدن نوشته شده است.

<div dir="ltr" align="left">

    curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh | less

</div>

دستور بالا فقط اسکریپت را نمایش می‌دهد. کاسپین را نصب یا به‌روز نمی‌کند.
برای ارتقا، دستور نصب را دوباره اجرا کنید. نصب‌کننده تازه‌ترین نسخه منتشرشده را انتخاب می‌کند و
تنظیمات ذخیره‌شده شما را نگه می‌دارد. پنل داخل همان فایل برنامه است. تغییرهای شاخه `main` پس از
آنکه در یک نسخه منتشر شوند به دست شما می‌رسند.

برای نصب یک نسخه مشخص، برچسب نسخه را در مثال زیر عوض کنید:

<div dir="ltr" align="left">

    sudo env CASPIAN_VERSION=v0.3.1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh)"

</div>

<a id="forgotten-panel-password"></a>
### فراموشی رمز پنل

روی دستگاه کاسپین، این دستور را در ترمینال یا از راه SSH اجرا کنید:

```bash
sudo /usr/local/bin/caspian reset-password
```

این دستور یک رمز تازه برای پنل چاپ می‌کند و پنل را دوباره راه‌اندازی می‌کند. تنظیمات پروکسی و
وای‌فای ذخیره می‌ماند. با رمز تازه در صفحه ورود وارد شوید. در Windows، دستور
`& "$env:ProgramFiles\Caspian\caspian.exe" reset-password` را در پنجره PowerShell با دسترسی مدیر
اجرا کنید. نصب دوباره کاسپین رمز شما را بازنشانی نمی‌کند.

<a id="verifying-a-download-yourself"></a>
### بررسی فایل دانلودشده به دست خودتان

هر نسخه یک فایل `SHA256SUMS` دارد. نصب‌کننده آن را برای شما بررسی می‌کند و خودتان هم می‌توانید
جداگانه بررسی کنید:

<div dir="ltr" align="left">

    curl -fsSLO https://github.com/Iman/caspian/releases/latest/download/caspian-linux-arm64
    curl -fsSLO https://github.com/Iman/caspian/releases/latest/download/SHA256SUMS
    sha256sum -c SHA256SUMS --ignore-missing

</div>

این بررسی ثابت می‌کند که فایل شما همان فایلی است که در نسخه منتشر شده است. ثابت نمی‌کند چه کسی
آن نسخه را ساخته است. فایل‌ها را GitHub Actions از یک commit برچسب‌دار می‌سازد. فرآیند ساخت در همین
مخزن، در [`.github/workflows/release.yml`](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)، قرار دارد. پس می‌توانید روش ساخت را بخوانید،
هرچند نمی‌توان ساخت را به طور مستقل و دقیق تکرار کرد.

<a id="manual-build-it-yourself"></a>
#### ساخت دستی برنامه

استفاده از روش خودکار الزامی نیست. برای ساخت از کد منبع به Go 1.27 یا تازه‌تر نیاز دارید. فایلی که
می‌سازید همان کارکرد را دارد.

<div dir="ltr" align="left">

    git clone https://github.com/Iman/caspian.git
    cd caspian
    go build -trimpath -o caspian ./cmd/caspian
    sudo CASPIAN_LOCAL_BINARY="$PWD/caspian" bash install.sh

</div>

`CASPIAN_LOCAL_BINARY` به نصب‌کننده می‌گوید به جای دانلود، از فایلی که ساخته‌اید استفاده کند.
بقیه کارهای نصب‌کننده، یعنی ساختن حساب سرویس، پوشه‌ها، واحدهای systemd و مجوزهای آن‌ها، مانند
قبل انجام می‌شود.

برای ساختن فایل Pi روی یک کامپیوتر دیگر (cross-compile):

<div dir="ltr" align="left">

    GOOS=linux GOARCH=arm64 go build -trimpath -o caspian-linux-arm64 ./cmd/caspian
    GOOS=linux GOARCH=arm GOARM=6 go build -trimpath -o caspian-linux-arm ./cmd/caspian

</div>

در ساخت 32 بیتی، `GOARM=6` اختیاری نیست. دستگاه‌های `armv6l` و `armv7l` هر دو همان فایل `arm`
را نصب می‌کنند. بنابراین فایل ساخته‌شده برای ARMv7 روی هر Pi 1، Zero و Zero W که آن را نصب کند از
کار می‌افتد. فرآیند انتشار این را با `readelf` بررسی می‌کند و اگر فایل معماری خود را نادرست نشان دهد،
آن را منتشر نمی‌کند.

پیش از اعتماد به فایلی که ساخته‌اید، اسکریپت بررسی (gate) را اجرا کنید:

<div dir="ltr" align="left">

    bash scripts/gate.sh

</div>

این اسکریپت قالب‌بندی، vet، همه آزمون‌ها با آشکارساز race، حداقل پوشش هر بسته، لایه آزمون‌های
مرجع (golden)، بررسی حریم خصوصی و بخشی از آزمون‌های سریع اولیه (smoke) را اجرا می‌کند. اگر چیزی ناموفق
باشد، با کد خطای غیرصفر پایان می‌یابد. خروجی آن را به دستور دیگری وصل (pipe) نکنید. پوسته وضعیت
آخرین دستور را گزارش می‌کند، پس اگر خروجی را به `tail` بدهید، نتیجه‌ای را که می‌خواستید از دست می‌دهید.

<!-- SNI upstream credits -->

منابع جعل SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0)، همراه با WinDivert (LGPL-3.0) روی Windows x64.
[مجوزهای اشخاص ثالث، نسخه‌های منبع و قدردانی](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: راه‌اندازی و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>


<!-- English-source-sha256: 80a355b500e1e51d6fa69c8ef3ebd617c142a0165b53436b8f3abf7f349172ab -->
