<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<a id="releases-and-maintenance"></a>
# Sürümler ve bakım



[Caspian wiki'si](https://github.com/Iman/caspian/wiki/Home.tr)

İndirme doğrulaması, güncellemeler ve mevcut kaldırma prosedürleri için kurulum kılavuzunu kullanın. Paketleme ve sürüm otomasyonu depoda kalır.



v0.3.1 sürümü: Windows'ta Caspian, güvenlik duvarı kurallarını kaldırmadan önce erişim noktasını kapatır ve artık var olmayan bir ağ bağdaştırıcısına ait kayıtlar kendiliğinden temizlenir. Windows kurulum programı soru sormadan kurulum yapabilir; ardından Caspian Control bir panel parolası oluşturmayı önerir. Her pakette, içerilen tüm bileşenlerin lisans metinleri bulunur; Linux'ta `caspian licenses` bunları yazdırır.

v0.3.0 sürümü on iki bağlantı yöntemi ekler: WireGuard, AmneziaWG, TUIC v5, AnyTLS, NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, köprülerle Tor ve DNS tüneli. Ayrıca sing-box JSON ve SIP008 okur.

v0.2.14, tünel testlerindeki port çakışmalarında başlatmayı en fazla beş kez dener. Regresyon testleri ekler ve ana CI eylemlerini Node.js 24'e günceller. Bu değişiklikler [12 numaralı birleştirme isteğinde](https://github.com/Iman/caspian/pull/12) yer alır.

Her sürüm etiketi, sürüm iş akışını başlatır. İş akışı önce gerekli derleme kontrollerini çalıştırır, ardından Linux ikili dosyalarını ve Windows ile macOS yükleyicilerini derler. Bu dosyaları ve `SHA256SUMS` dosyasını `release-<tag>` adlı bir Actions derleme çıktısında saklar.

Proje sorumlusu derleme çıktısını indirir, sağlama toplamlarını ve sürümü doğrular. Ardından kendi GitHub hesabıyla tüm dosyaları bir sürüm taslağına yükler ve taslağı yayımlar. GitHub, yayımdan sonra etiketi ve sürüm dosyalarını kilitler.

`v1.2.3-rc.1` gibi son ek içeren etiketler ön sürüm olarak yayımlanmalıdır. Ön sürüm, en son kararlı sürümün yerini almamalıdır.

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)



<!-- Caspian guide navigation -->

Caspian kılavuzları: [kurulum ve desteklenen protokoller](https://github.com/Iman/caspian/wiki/Home.tr) · [DPI'yı aşmak için SNI sahtekarlığı: kurulum ve sınırlar](https://github.com/Iman/caspian/wiki/SNI-Spoofing.tr).


<!-- English-source-sha256: 388d05ff550895c3c364d4f02872d429ca03191be3574a3a512884e32121cc2e -->
