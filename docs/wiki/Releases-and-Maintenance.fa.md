<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<div dir="rtl" align="right">

<a id="releases-and-maintenance"></a>
# انتشار و نگهداری



[ویکی کاسپین](https://github.com/Iman/caspian/wiki/Home.fa)

از راهنمای نصب برای تأیید دانلود، به‌روزرسانی‌ها و مراحل حذف موجود استفاده کنید. بسته بندی و اتوماسیون انتشار در مخزن باقی می ماند.



نسخه v0.3.0 دوازده روش اتصال اضافه می‌کند: WireGuard، AmneziaWG، TUIC v5، AnyTLS، NaiveProxy، ShadowTLS، Mieru، Juicity، Hysteria 1، ShadowsocksR، Tor با بریج و تونل DNS. همچنین sing-box JSON و SIP008 را می‌خواند.

نسخه v0.2.14 تلاش دوباره برای درگاه‌های اشغال‌شده در آزمون‌های تونل را به پنج تلاش محدود می‌کند. این نسخه آزمون‌های رگرسیون را اضافه می‌کند و اکشن‌های گردش‌کار اصلی <span dir="ltr">CI</span> را به <span dir="ltr">Node.js 24</span> به‌روزرسانی می‌کند. این تغییرات در [درخواست ادغام شماره ۱۲](https://github.com/Iman/caspian/pull/12) آمده‌اند.

هر برچسب نسخه، گردش‌کار انتشار را آغاز می‌کند. این گردش‌کار ابتدا آزمون‌های لازم برای ساخت را اجرا می‌کند. سپس فایل‌های اجرایی <span dir="ltr">Linux</span> و نصب‌کننده‌های <span dir="ltr">Windows</span> و <span dir="ltr">macOS</span> را می‌سازد. این فایل‌ها و `SHA256SUMS` در یک خروجی <span dir="ltr">Actions</span> با نام `release-<tag>` ذخیره می‌شوند.

نگهدارنده پروژه این خروجی را دانلود می‌کند و جمع‌های وارسی و نسخه را بررسی می‌کند. سپس با حساب <span dir="ltr">GitHub</span> خود، همه فایل‌ها را در پیش‌نویس انتشار بارگذاری و نسخه را منتشر می‌کند. پس از انتشار، <span dir="ltr">GitHub</span> برچسب و فایل‌های انتشار را قفل می‌کند.

برچسب‌های دارای پسوند، مانند `v1.2.3-rc.1`، باید به‌صورت پیش‌انتشار منتشر شوند. پیش‌انتشار نباید جایگزین آخرین نسخه پایدار شود.

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)



<!-- Caspian guide navigation -->

راهنماهای کاسپین: [راه اندازی و پروتکل های پشتیبانی شده](https://github.com/Iman/caspian/wiki/Home.fa) · [جعل SNI برای دور زدن DPI: راه اندازی و محدودیت ها](https://github.com/Iman/caspian/wiki/SNI-Spoofing.fa).

</div>


<!-- English-source-sha256: 086208cb00e1b83de9af7f1b5a74a77af2b90466de7d2d2fb65132f9b2343f29 -->
