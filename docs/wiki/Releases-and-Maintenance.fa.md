<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<div dir="rtl" align="right">

<a id="releases-and-maintenance"></a>
# انتشار و نگهداری

[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

برای بررسی فایل دانلودشده، به‌روزرسانی و روش‌های حذف موجود، راهنمای نصب را بخوانید. بسته‌بندی و خودکارسازی انتشار در مخزن قرار دارد.

نسخه v0.3.1: در Windows، کاسپین پیش از برداشتن قانون‌های فایروال خود، هات‌اسپات را خاموش می‌کند و سابقه‌های مربوط به آداپتور شبکه‌ای که دیگر وجود ندارد خودبه‌خود پاک می‌شود. برنامه نصب Windows می‌تواند بدون پرسش نصب کند و سپس Caspian Control پیشنهاد می‌کند یک رمز پنل ساخته شود. هر بسته متن پروانه همه اجزای همراه را دارد و در Linux دستور `caspian licenses` آن‌ها را چاپ می‌کند.

نسخه v0.3.0 دوازده روش اتصال اضافه می‌کند: WireGuard، AmneziaWG، TUIC v5، AnyTLS، NaiveProxy، ShadowTLS، Mieru، Juicity، Hysteria 1، ShadowsocksR، Tor با بریج و تونل DNS. این نسخه sing-box JSON و SIP008 را هم می‌خواند.

نسخه v0.2.14 تلاش دوباره در برابر تداخل پورت در آزمون تونل را به پنج بار محدود می‌کند. این نسخه آزمون‌های رگرسیون اضافه می‌کند و اکشن‌های اصلی CI را به Node.js 24 می‌رساند. این تغییرات در [Pull request #12](https://github.com/Iman/caspian/pull/12) آمده است.

هر برچسب نسخه، گردش‌کار انتشار را آغاز می‌کند. گردش‌کار ابتدا دروازه ساخت (build gate) را اجرا می‌کند. سپس فایل‌های اجرایی Linux و نصب‌کننده‌های Windows و macOS را می‌سازد. این فایل‌ها و `SHA256SUMS` را در یک خروجی Actions با نام `release-<tag>` ذخیره می‌کند.

نگهدارنده پروژه این خروجی را دانلود می‌کند و جمع‌های وارسی و نسخه آن را بررسی می‌کند. سپس با حساب GitHub خود همه فایل‌ها را در یک انتشار پیش‌نویس بارگذاری و آن را منتشر می‌کند. پس از انتشار، GitHub برچسب و فایل‌های انتشار را قفل می‌کند.

برچسب دارای پسوند، مانند `v1.2.3-rc.1`، باید به صورت پیش‌انتشار (prerelease) منتشر شود. پیش‌انتشار نباید جای آخرین نسخه پایدار را بگیرد.

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)

<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه‌اندازی و پروتکل‌های پشتیبانی‌شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای عبور از DPI: تنظیم و محدودیت‌ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>

<!-- English-source-sha256: 388d05ff550895c3c364d4f02872d429ca03191be3574a3a512884e32121cc2e -->
