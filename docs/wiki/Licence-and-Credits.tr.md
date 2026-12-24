<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur)

</div>

<a id="licence-and-credits"></a>
# Lisans ve krediler



[Caspian wiki'si](https://github.com/Iman/caspian/wiki/Home.tr)

> Bu kılavuz mevcut README'den alınmıştır. Ölçümleri orijinal tarihlerini koruyor; bu belgeleme hamlesi yeni bir test çalıştırmasını bildirmez.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="licence"></a>
## Lisans

AGPL-3.0-or-later, bölüm 7 kapsamında üç ek terimle birlikte. Üçü de
Bölüm 7, yazılımla yapabileceklerinize izin verir ve hiçbiri bunları kısıtlamaz:
telif hakkı bildirimini, bu atıf ve görünür bir referansı koruyun
Caspian projesi herhangi bir kullanıcı arayüzünde; sürümünüzü değiştirilmiş olarak işaretleyin
onu değiştir; ve yazarların veya projenin adlarını tanıtım amacıyla kullanmayın,
bu isimler adına bağış, sponsorluk veya hibe talep etmek de buna dahildir.
tam metin [`LICENSE`](https://github.com/Iman/caspian/blob/main/LICENSE)'de, terimler ise [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE)'dedir.

Bu üçüncü terim, İSİMLERİN kullanımını kısıtlar, başka hiçbir şeyi kısıtlamaz. Sen özgür kal
AGPL kapsamındaki yazılımı herhangi bir amaçla çalıştırın, inceleyin, değiştirin ve yeniden dağıtın.
Ticari bir amacı da içeren bir amaç. Yapamayacağınız şey para toplamaktır
yazarların adı.

GPL yerine AGPL seçilmiştir, çünkü bu program genellikle başkalarının bağlandığı bir hizmet olarak çalıştırılır ve 13. bölüm yalın GPL'in bıraktığı boşluğu kapatır. Serbest bir lisans kullanılamaz, çünkü ikili dosya GPL-3.0 kodunu statik olarak bağlar: `github.com/enfein/mieru`, `github.com/metacubex/mihomo`, `github.com/sagernet/sing`, `github.com/sagernet/sing-quic` ve `github.com/anytls/sing-anytls`. Bu yüzden birleşik eser GPL ailesi koşullarında olmalıdır; MIT veya Apache-2.0 kullanılamaz. Yeni yöntemler ve biçimler v0.3.0 sürümündedir.

<a id="built-on"></a>
## Üzerine inşa edildi

Caspian, diğer insanların çalışmalarını çevreleyen az miktarda koddur. Motor
xray-core ve paylaşım bağlantısı ayrıştırıcısı XTLS'dir. Hiçbir proje bunu onaylamıyor
bir; iş kendilerine ait olduğu için kredilendirilirler.

| Proje | Lisans | Burada ne işe yarıyor? |
|---|---|---|
| [xray-core](https://github.com/xtls/xray-core) | MPL-2.0 | Ayrı bir program olarak çalıştırmak yerine süreç içinde bağlantılı proxy motoru |
| [libXray](https://github.com/XTLS/libXray) | MIT | `third_party/libxray-share/` kapsamında sunulan paylaşım bağlantısı ayrıştırıcısı |
| [REALITY](https://github.com/xtls/reality) | MPL-2.0 | TLS kamuflaj taşımacılığı |
| [uTLS](https://github.com/refraction-networking/utls) | BSD-3-Clause | TLS parmak izi taklidi |
| [quic-go](https://github.com/apernet/quic-go) | MIT | QUIC yığını Hysteria2 çalışır |
| [sing](https://github.com/sagernet/sing), [sing-quic](https://github.com/sagernet/sing-quic), [sing-anytls](https://github.com/anytls/sing-anytls) | GPL-3.0-or-later | TUIC v5, Hysteria 1 ve AnyTLS ile bu projenin copyleft olmasının nedeni |
| [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) | MIT | AmneziaWG |
| [wireguard-go](https://github.com/WireGuard/wireguard-go) | MIT | WireGuard |
| [Go](https://go.dev/) | BSD-3-Clause | Programın içindeki Go çalışma zamanı ve standart kitaplığı |
| [quic-go (sagernet)](https://github.com/SagerNet/quic-go) | MIT | TUIC'in üzerinde çalıştığı QUIC yığını |
| [mieru](https://github.com/enfein/mieru) | GPL-3.0-or-later | Mieru |
| [mihomo](https://github.com/MetaCubeX/mihomo) | GPL-3.0 | ShadowsocksR |
| [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) | GPL-3.0-or-later | ShadowTLS |
| [vaydns](https://github.com/net2share/vaydns) | CC0-1.0 | DNS (dnstt, VayDNS) |
| [kcp-go](https://github.com/xtaci/kcp-go), [smux](https://github.com/xtaci/smux) | MIT | DNS (dnstt, VayDNS) |
| [juicity](https://github.com/juicity/juicity) v0.5.0, Copyright (c) 2023 juicity | AGPL-3.0 | Juicity |
| [daeuniverse/outbound](https://github.com/daeuniverse/outbound) c607702d1c85, Copyright (c) 2022-2024 daeuniverse Organization | AGPL-3.0 | Juicity |
| [netlink](https://github.com/vishvananda/netlink) | Apache-2.0 | Arayüzler, adresler ve rotalar |
| [miekg/dns](https://github.com/miekg/dns) | BSD-3-Clause | DNS mesajı işleme |
| [gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause | WebSocket aktarımı |
| [Wintun](https://www.wintun.net/) | Wintun Önceden Oluşturulmuş İkili Lisans | Windows'ta imzalı `wintun.dll` tünel sürücüsü |
| [.NET çalışma zamanı ve Windows Forms](https://github.com/dotnet/runtime) | MIT; bazı dosyalar .NET Library License | Bağımsız Windows yardımcısı ve tepsi uygulaması çalışma zamanı |
| `System.ServiceProcess.ServiceController` | MIT | `CaspianControl.exe`'den Windows hizmet kontrolü |

Windows kurulumu `wintun.dll`'yi içerir. SNI yapısı ayrıca Windows x64'te WinDivert'i de içerir.
Caspian, resmi imzalı Wintun 0.14.1 ikili dosyasını değişiklik yapmadan dağıtır.
Lisansı şuradadır
[`third_party/wintun/PREBUILT-BINARIES-LICENSE.txt`](https://github.com/Iman/caspian/blob/main/third_party/wintun/PREBUILT-BINARIES-LICENSE.txt) ve şuraya kopyalanır:
Kurulum sırasında `C:\Program Files\Caspian\WINTUN-LICENSE.txt`.

`caspian-tethering.exe` ve `CaspianControl.exe` bağımsız .NET'tir
programlar. .NET bileşenleri yürütülebilir dosyaların içindedir, yanında değil
bunları ekstra DLL'ler olarak kullanın. .NET lisansı ve bildirimleri `third_party/dotnet/`'de bulunmaktadır.
Mobile Hotspot yardımcı programı `caspian-tethering.exe`, Caspian ile birlikte yüklenir ve Windows SDK projeksiyonundan `Microsoft.Windows.SDK.NET.dll` ile `WinRT.Runtime.dll` dosyalarını içerir. Microsoft'un bu dosyalara ilişkin koşulları, bir programın parçası olarak yeniden dağıtılmalarına izin verir.

Lisans metinlerinin tamamı `THIRD-PARTY-LICENSES.txt` dosyasındadır. Windows bu dosyayı `LICENSE.txt` ve `NOTICE.txt` ile birlikte `C:\Program Files\Caspian` klasörüne kurar. macOS disk görüntüsünde aynı üç dosya bulunur; `Caspian.app` bunları `Contents/Resources` içinde tutar. Linux'ta yükleyici `LICENSE`, `NOTICE` ve `THIRD-PARTY-LICENSES.txt` dosyalarını `/usr/local/share/doc/caspian/` dizinine yazar; `caspian licenses` metinleri yazdırır.

Başka projelerden uyarlanan ve `internal/outbound/juicity/juicity.go` dosyasında bulunan Juicity kodu AGPL-3.0-only lisanslıdır. Erişim noktası yardımcı programı `caspian-tethering`, `Microsoft.Windows.SDK.NET.dll` ve `WinRT.Runtime.dll` için AGPL'nin 7. bölümü uyarınca ek bir izne sahiptir; bu iki dosya Microsoft'un koşullarına tabi kalır.

Ayrıca `hostapd`, `dnsmasq`, `nftables`, `iw` ve `iproute2`'ye de ihtiyacı vardır.
makine. Bunlar bağlantılı olmak yerine ayrı programlar olarak çalışırlar, dolayısıyla
lisanslar bunu etkilemez, ancak onlar olmadan cihaz bir hiçtir.

[`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) tam kaydı taşır: ikili dosyadaki her modül, lisans okunur
kendi lisans dosyasından ve uyumluluk gerekçesinden.



<!-- SNI upstream credits -->

SNI kimlik sahtekarlığı kredileri: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0), Windows x64'te WinDivert (LGPL-3.0) ile.
[Üçüncü taraf lisanslar, kaynak sürümleri ve krediler](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<a id="sni-idea-acknowledgements"></a>
## SNI fikir teşekkürleri

Caspian ayrıca SNI çalışmalarına bilgi sağlayan fikirler ve uygulama karşılaştırmaları için bu projelerin yazarlarına ve katkıda bulunanlara teşekkür ediyor.
Kodları ve yürütülebilir dosyaları paketlenmemiştir.

- [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof): SNI yönlendirme karşılaştırmasına gidin.
- [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust): Rust SNI uygulaması ve özellik karşılaştırması.
- [bol-van/zapret](https://github.com/bol-van/zapret): DPI atlatma stratejileri ve teşhisleri.
- [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI): DPI atlatma stratejileri.
- [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android): Android SNI entegrasyon fikirleri.

Uyarlanmış kod, yukarı akış lisansını ve bildirimlerini korur.
Fikir onayları, kodun kopyalanmasına izin vermez veya onaylandığı anlamına gelmez.
İncelenen sürümler, lisanslar ve kullanım kapsamı için [üçüncü taraf kredileri](https://github.com/Iman/caspian/wiki/Third-Party-Credits.tr)'ye bakın.

<!-- Caspian guide navigation -->

Caspian kılavuzları: [kurulum ve desteklenen protokoller](https://github.com/Iman/caspian/wiki/Home.tr) · [DPI'yı aşmak için SNI sahtekarlığı: kurulum ve sınırlar](https://github.com/Iman/caspian/wiki/SNI-Spoofing.tr).

[WinDivert — Fesleğen (fesleğen00)](https://github.com/basil00/WinDivert/tree/v2.2.2): Windows x64, LGPL-3.0.


<!-- English-source-sha256: e0b8888795b2f111168e7ff666d10a0a8e852355f6c8df8d114344aa753f2f75 -->
