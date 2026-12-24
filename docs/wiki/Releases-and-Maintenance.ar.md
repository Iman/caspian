<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<div dir="rtl" align="right">

<a id="releases-and-maintenance"></a>
# الإصدارات والصيانة



[ويكي Caspian](https://github.com/Iman/caspian/wiki/Home.ar)

استخدم دليل التثبيت للتحقق من التنزيل والتحديثات وإجراءات الإزالة المتاحة. تبقى أتمتة التعبئة والتغليف والإصدار في المستودع.



الإصدار v0.3.1: على Windows، يوقف Caspian نقطة الاتصال قبل أن يزيل قواعد جدار الحماية الخاصة به، وتُمحى من تلقاء نفسها السجلات المتعلقة بمحوّل شبكة لم يعد موجودًا. يمكن لبرنامج إعداد Windows أن يثبّت دون أسئلة، ثم يعرض Caspian Control إنشاء كلمة مرور للوحة. تحتوي كل حزمة على نصوص تراخيص جميع المكوّنات المضمّنة، وعلى Linux يطبعها الأمر `caspian licenses`.

يضيف الإصدار v0.3.0 اثنتي عشرة طريقة اتصال: WireGuard وAmneziaWG وTUIC v5 وAnyTLS وNaiveProxy وShadowTLS وMieru وJuicity وHysteria 1 وShadowsocksR وTor مع الجسور ونفق DNS. ويقرأ أيضًا sing-box JSON وSIP008.

يحدد الإصدار v0.2.14 عدد محاولات بدء اختبارات النفق عند تعارض المنافذ بخمس محاولات كحد أقصى. ويضيف اختبارات انحدار ويحدّث إجراءات <span dir="ltr">CI</span> الرئيسية لتعمل على <span dir="ltr">Node.js 24</span>. يتضمن [طلب الدمج رقم 12](https://github.com/Iman/caspian/pull/12) هذه التغييرات.

تبدأ كل علامة إصدار سير عمل الإصدار. يشغّل سير العمل فحوص البناء المطلوبة، ثم يبني ملفات <span dir="ltr">Linux</span> التنفيذية وبرامج تثبيت <span dir="ltr">Windows</span> و<span dir="ltr">macOS</span>. ويحفظ هذه الملفات وملف `SHA256SUMS` في ناتج بناء من <span dir="ltr">Actions</span> باسم `release-<tag>`.

ينزّل مسؤول المشروع ناتج البناء ويتحقق من المجاميع الاختبارية ورقم الإصدار. ثم يستخدم حسابه على <span dir="ltr">GitHub</span> لرفع جميع الملفات إلى مسودة إصدار، وينشرها بعد ذلك. يقفل <span dir="ltr">GitHub</span> العلامة وملفات الإصدار بعد النشر.

العلامات ذات اللاحقة، مثل `v1.2.3-rc.1`، تتطلب إصدارًا تجريبيًا. يجب ألا يحل الإصدار التجريبي محل أحدث إصدار مستقر.

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)



<!-- Caspian guide navigation -->

أدلة Caspian: [الإعداد والبروتوكولات المدعومة](https://github.com/Iman/caspian/wiki/Home.ar) · [انتحال SNI للتحايل على DPI: الإعداد والحدود](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ar).

</div>


<!-- English-source-sha256: 388d05ff550895c3c364d4f02872d429ca03191be3574a3a512884e32121cc2e -->
