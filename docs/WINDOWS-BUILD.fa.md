<div dir="ltr" align="left">

[English](WINDOWS-BUILD.md) · [فارسی](WINDOWS-BUILD.fa.md) · [Русский](../README.ru.md) · [中文](../README.zh.md)

</div>

<div dir="rtl" align="right">

# ساخت محلی Windows

نسخهٔ انگلیسی مرجع این سند است. آزمون‌ها برابری شناسه‌ها و پیوندها را بررسی می‌کنند.
از پوشهٔ مخزن اجرا کنید:

<div dir="ltr" align="left">

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\build-windows.ps1
```

</div>

این فرمان برنامهٔ Go، ابزار کمکی هات‌اسپات، برنامهٔ دسکتاپ و نصب‌کننده را می‌سازد.
نسخهٔ پیش‌فرض <bdi dir="ltr">`0.0.0`</bdi> و معماری پیش‌فرض <bdi dir="ltr">`x64`</bdi> است.
ساخت به دسترسی مدیر نیاز ندارد.

ابزارهای لازم:

- Go 1.27 یا جدیدتر
- .NET SDK 9 یا جدیدتر
- Inno Setup 6 در پوشهٔ نصب استاندارد یا روی <bdi dir="ltr">`PATH`</bdi>

Go و .NET باید روی <bdi dir="ltr">`PATH`</bdi> باشند.
اولین ساخت برای وابستگی‌ها و Wintun به اینترنت نیاز دارد.
ساخت Wintun را در <bdi dir="ltr">`.cache`</bdi> ذخیره و در هر اجرا چک‌سام آن را مقایسه می‌کند.
چک‌سام محتوای مورد انتظار فایل را مشخص می‌کند.

برای نسخهٔ مشخص یا ARM64 اجرا کنید:

<div dir="ltr" align="left">

```powershell
.\build-windows.ps1 -Version 1.2.3 -Architecture arm64
```

</div>

خروجی‌ها:

- نصب‌کننده: <bdi dir="ltr">`out\installer\CaspianSetup-0.0.0-windows-x64.exe`</bdi>
- چک‌سام نصب‌کننده: همان مسیر با پسوند <bdi dir="ltr">`.sha256`</bdi>
- برنامه و ابزارهای کمکی: <bdi dir="ltr">`packaging\windows\installer\payload\x64\`</bdi>

مسیرها نسخه و معماری انتخاب‌شده را به کار می‌برند.
نصب‌کننده محیط اجرای .NET و Wintun را شامل می‌شود.
فرمان نصب‌کننده را می‌سازد اما آن را اجرا نمی‌کند.
اجرای نصب‌کننده به دسترسی مدیر نیاز دارد.

این فرمان از همان سازندهٔ گردش کار انتشار استفاده می‌کند.
اگر ساخت یا مقایسهٔ نسخه، معماری یا چک‌سام شکست بخورد، متوقف می‌شود.
مجموعهٔ کامل آزمون‌ها را اجرا نمی‌کند.

## فایل‌های جعل SNI

ساخت x64 همچنین WinDivert 2.2.2-A و آرشیو منبع v2.2.2 را دریافت می‌کند.
اسکریپت پیش از بسته‌بندی هر آرشیو، هش SHA256 ثابت‌شده را بررسی می‌کند.
نصب‌کننده DLL، درایور امضاشده، آرشیو منبع، مجوز و انتساب را شامل می‌شود.
ساخت ARM64 بدون WinDivert است و جعل SNI را پشتیبانی نمی‌کند.
[تنظیم SNI](SNI.fa.md) و [مجوزهای شخص ثالث](THIRD-PARTY.fa.md) را ببینید.

<!-- SNI upstream credits -->

منبع جعل SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) با GPL-3.0 و WinDivert با LGPL-3.0 در Windows x64.
[مجوزها، نسخه‌های منبع و انتساب شخص ثالث](THIRD-PARTY.fa.md).

<!-- Caspian guide navigation -->

راهنماهای Caspian: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](../README.fa.md) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](SNI.fa.md).

</div>
