<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur)

</div>

<a id="protocols-and-transports"></a>
# Protokoller ve aktarımlar



[Caspian wiki'si](https://github.com/Iman/caspian/wiki/Home.tr)

> Bu kılavuz mevcut README'den alınmıştır. Ölçümleri orijinal tarihlerini koruyor; bu belgeleme hamlesi yeni bir test çalıştırmasını bildirmez.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-you-can-paste-and-what-it-will-refuse"></a>
## Neyi yapıştırabilirsiniz ve neyi reddedecek

Yapılandırmayı getiriyorsunuz. Bu, kutunun kabul ettiği koddan alınan şeydir.
bir istek listesinden ziyade kabul etmeyi yapar. Her sıra ölçüldü
`internal/link` ve sabitlenmiş motor.

|  | Çalışıyor | Reddedildi |
|---|---|---|
| Bağlantıları paylaş | `vless://` `vmess://` `ss://` `socks://` `trojan://` `hysteria2://` `hy2://` `tuic://` `anytls://` `wireguard://` `naive+https://` `mierus://` `mieru://` `juicity://` `hysteria://` `ssr://` | `naive+quic://` `snell://` `ssh://` |
| Yapıştırılan belgeler | Clash ve Clash.Meta YAML, tam bir xray JSON yapılandırması veya bunlardan oluşan bir JSON dizisi (v2rayN veya v2rayNG "Custom" yapılandırması, xray için sunulan bir BPB aboneliği), her satıra bir bağlantı listesi, bir base64 abonelik blobu, sing-box JSON, SIP008, WireGuard / AmneziaWG `.conf` | bir abonelik URL'si, base64 ile sarılmış bir Clash belgesi, proxy'si başka bir outbound üzerinden bağlanan bir xray JSON yapılandırması, ilk satırı yorum olan metin |
| Taşımalar | `raw` (aynı zamanda `tcp` olarak da yazılır), `ws`, `grpc`, `httpupgrade`, `xhttp` (ayrıca `splithttp`), `kcp` ve `mkcp` | `h2`, `h3`, `http`, `quic`, `gun` |
| Güvenlik | `none`, `tls`, `reality` | `xtls` (eski tür), `allowInsecure` |
| VLESS akışı | `xtls-rprx-vision`, `xtls-rprx-vision-udp443` veya hiçbiri | diğer tüm değerler |

Reddedilen sütundaki `h2` ve `h3` taşıma İSİMLERİ'dir. HTTP/2 ve HTTP/3
kendileri taşınır: `type=xhttp` ile `security=tls` ve TLS ALPN
hangisi olduğuna karar verir. Bkz. [HTTP/2 ve HTTP/3 farklı bir şekilde taşınır
ad](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr#http2-and-http3-are-carried-under-a-different-name).

Altı şey insanları şaşırttığı için dipnot yerine burada yer alıyorlar:

Listedeki her giriş kullanılabilir. Kırk sunucu yapıştırın; panel birini seçmeniz için hepsini listeler. Siz seçene kadar ilki kullanılır. `ss://` ve `socks://`'nin base64 formuna ihtiyacı var Kullanıcı bilgilerinin ve düz `method:password@host` yazımı reddetti. REALITY yalnızca `raw`, `xhttp` ve `grpc` üzerinde çalışır; WebSocket, daha sonra başarısız olmak yerine, yapıştırma zamanında motor tarafından reddedilir. Motorun kendisi küçük olmasa da `security=` burada küçük harf olmalıdır. ve büyük harf `TLS` size `none` olarak bildirilir. Bir `plugin=` `ss://` bağlantısındaki parametre, söylenmeden göz ardı edilir. Ve bir abonelik Yapılandırma kutusuna yapıştırılan URL reddedildi çünkü bu kutu yapılandırmaları alıyor: adresi yanındaki abonelik alanına gider ve Caspian yalnızca onu getirir düğmeye bastığınızda tünelden.

Tam bir xray JSON yapılandırması yalnızca proxy'si için okunur, başka hiçbir şey için
değil. Her nesne listede bir giriştir ve remarks alanıyla adlandırılır. Her birinden proxy
etiketli outbound alınır, yoksa bir proxy protokolündeki ilk outbound; stream ayarları
yazıldığı gibi korunur, buna finalmask, soket seçenekleri, bir TCP HTTP başlığı ve TLS parmak
izi, ALPN ve sunucu adı dahildir. Yapılandırmanın inbound'ları, yönlendirmesi, DNS'i,
policy'si ve diğer outbound'ları yok sayılır, çünkü bunlara kutu kendisi karar verir. İçinde
proxy sunucusu olmayan bir yapılandırma, örneğin proxy'si bir freedom outbound olan bir BPB
girişi, reddedilir. dialer proxy veya proxy settings ile başka bir outbound üzerinden
zincirlenen bir proxy de reddedilir: bunun yerine parçayı (fragment) proxy'nin kendi
finalmask'ına koyun, BPB zaten böyle yazar.

Bunlardan hangisinin gerçek bayt taşıdığı ve hangisinin olduğu da dahil olmak üzere resmin tamamı
çıkış adresinin yakalandığı donanımda uçtan uca kanıtlanmıştır.
[Protokoller ve aktarımlar](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr#protocols-and-transports). Bunlar üç farklı
iddiaları var ve bu proje bunların bulanıklaşmasına izin vermiyor.

<a id="protocols-and-transports-1"></a>
## Yeni yöntemler ve biçimler

Yeni yöntemler ve biçimler v0.3.0 sürümündedir.

WireGuard, AmneziaWG, TUIC v5 ve AnyTLS yapıştırılıp çalıştırılabilir. sing-box JSON ve SIP008 de öyle. Bir Clash profili `wireguard`, `tuic` ve `anytls` vekilleri de içerebilir. Bir listede yeni türdeki bağlantılar eski türlerden sonra numaralanır; böylece kaydedilmiş seçim aynı sunucuda kalır.

Dördü de TCP ve UDP taşır. `test/tunnel` içindeki otomatik testler trafiği açık kitaplıklarla kurulan sunuculardan geçirir. Bağlanma şeklinizi veya yerinizi değiştirecek olup cihazın uyamayacağı bir ayar sessizce atılmaz, reddedilir.

### WireGuard

Bir WireGuard `.conf` dosyası, bir `wireguard://` bağlantısı, bir sing-box `wireguard` endpoint veya bir Clash `wireguard` vekili yapıştırın.

```
[Interface]
PrivateKey = CLIENT_PRIVATE_KEY
Address = 10.66.0.2/32

[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0
Endpoint = 192.0.2.1:51820
```

Reddedilenler: birden fazla peer; `0.0.0.0/0` içermeyen `AllowedIPs`; eksik veya hatalı anahtar; `PostUp`, `Table`, `FwMark` ve komut çalıştıran veya yönlendirmeyi değiştiren diğer satırlar. `DNS` satırı yok sayılır, çünkü DNS kararını cihaz verir. Sunucuya UDP ile ulaşılır; UDP engelleyen bir ağ bunu da engeller.

### AmneziaWG

`.conf` dosyasını AmneziaWG satırlarıyla birlikte yapıştırın. Cihaz `Jc`, `Jmin`, `Jmax`, `S1`, `S2`, `H1` ile `H4` arasını, `I1` ile `I5` arasını, `J1` ile `J3` arasını ve `Itime` değerini okur.

```
[Interface]
PrivateKey = CLIENT_PRIVATE_KEY
Address = 10.66.0.2/32
Jc = 4
Jmin = 40
Jmax = 70
S1 = 15
S2 = 25
H1 = 1111
H2 = 2222
H3 = 3333
H4 = 4444

[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0
Endpoint = 192.0.2.1:51820
```

Reddedilenler: daha yeni ayarlar olan `S3`, `S4` ve başlık aralıkları ile WireGuard için reddedilen her şey. Sunucuya UDP ile ulaşılır.

### TUIC v5

Bir `tuic://` bağlantısı, bir sing-box `tuic` outbound veya bir Clash `tuic` vekili yapıştırın.

```
tuic://11111111-2222-4333-8444-555555555555:PASSWORD@192.0.2.1:443?alpn=h3&congestion_control=bbr&sni=example.com
```

Bağlantıdan okunan parametreler `congestion_control`, `udp_relay_mode`, `alpn`, `sni`, `allow_insecure` ve `pcs` değerleridir. Başka her şey reddedilir; `disable_sni` ve sürüm 4 `token` de reddedilir. Sertifika doğrulanır ve motor `allow_insecure=1` değerini reddeder. Sunucuya UDP ile ulaşılır.

### AnyTLS

Bir `anytls://` bağlantısı, bir sing-box `anytls` outbound veya bir Clash `anytls` vekili yapıştırın.

```
anytls://PASSWORD@192.0.2.1:443/?sni=example.com
```

Bağlantıdan okunan parametreler `sni`, `insecure`, `alpn`, `fp` ve `pcs` değerleridir. TCP üzerinde TLS zorunludur ve motor `insecure=1` değerini reddeder. Sunucuya TCP ile ulaşılır. UDP bu bağlantının içinde taşınır; bu yüzden sunucu UDP over TCP sürüm 2 desteklemelidir.

### sing-box JSON ve SIP008

Bir sing-box belgesinden yalnızca sunucular alınır: outbound girdileri ve WireGuard endpoint girdileri. Yönlendirmesi, DNS ayarı ve grupları yok sayılır. `detour`, çoğullama, istemci sertifikası veya bilinmeyen bir gizleme reddedilir. Bir SIP008 belgesinden her sunucu alınır; eklenti gerektiren sunucu reddedilir.

```json
{"outbounds":[{"type":"tuic","server":"192.0.2.1","server_port":443,
  "uuid":"11111111-2222-4333-8444-555555555555","password":"PASSWORD",
  "tls":{"enabled":true,"server_name":"example.com"}}]}
```

```json
{"version":1,"servers":[{"server":"192.0.2.1","server_port":8388,
  "method":"aes-256-gcm","password":"PASSWORD"}]}
```

### Sınırlar

SNI sahteciliği bu yöntemlerin hiçbirine uygulanmaz. Panel, sunucunun yanıt verip vermediğini bir TCP bağlantısı açarak denetler. UDP ile erişilen sunucular (WireGuard, AmneziaWG, TUIC v5, Juicity, Hysteria 1, Hysteria2 ve UDP üzerinden Mieru) ile DNS tüneli ve Tor için bunu yapmaz. Bu yüzden böyle bir sunucu kapalıysa açılışta bildirilmez.

### Sekiz yöntem daha

Sekiz yöntem daha yapıştırılıp çalıştırılabilir: NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, köprülerle Tor ve DNS tüneli. Bunların test durumu [Test durumu](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr#test-status) bölümündedir.

| Yöntem | Ne yapıştırılır |
|---|---|
| NaiveProxy | `naive+https://` bağlantısı, naiveproxy `config.json` dosyası veya sing-box `naive` |
| ShadowTLS | `shadowtls` için `detour` içeren sing-box `shadowsocks` veya `shadow-tls` ile Clash `ss` |
| Mieru | `mierus://` veya `mieru://` bağlantısı ya da Clash `mieru` |
| Juicity | `juicity://` bağlantısı |
| Hysteria 1 | `hysteria://` bağlantısı, JSON istemci yapılandırması ya da Clash veya sing-box `hysteria` |
| ShadowsocksR | `ssr://` bağlantısı veya Clash `ssr` |
| Tor | Her satırda bir köprü: `obfs4`, `webtunnel`, `meek_lite` veya düz köprü. Birkaç satır tek bir giriş sayılır |
| DNS tüneli | Aşağıda gösterilen bir JSON nesnesi |

DNS tünelinin ne dnstt ne de VayDNS içinde standart bir paylaşım bağlantısı vardır; bu yüzden Caspian kendine özgü bir JSON nesnesi alır. `transport` değeri `udp`, `dot` veya `doh` olur. `resolver` `host:port` biçimindedir, `doh` için ise bir `https` adresidir. `username` ve `password` isteğe bağlıdır ve tünel sunucusunun arkasındaki SOCKS5 vekili içindir. `vaydns` değeri `true` ise VayDNS biçimi seçilir. Cihaz çözümleyiciyi tünelin dışından yönlendirir.

```json
{"dnstunnel":{"domain":"t.example.com","publicKey":"SERVER_PUBLIC_KEY_64_HEX",
  "transport":"doh","resolver":"https://doh.example.com/dns-query"}}
```

Tor tarafınızdan kurulmalıdır; Caspian onu birlikte sunmaz ve indirmez. ShadowTLS, NaiveProxy, DNS tüneli ve Tor UDP taşımaz. Mieru doğru bir saat ister. ShadowsocksR çağdaş bir koruma vermez ve `none` şifresi hiçbir şeyi şifrelemez. Buradaki NaiveProxy Chromium değildir ve tanınması daha kolaydır. `juicity-server` UDP paketlerini 2048 bayta keser.

ShadowTLS, NaiveProxy, DNS tüneli ve Tor ile cihazlarınızdan gelen UDP düşürülür ve asla doğrudan gönderilmez. Ad sorguları yine çalışır, çünkü cihaz çözümleyicilerine vekil üzerinden TCP ile sorar. UDP kapalı olan bir Hysteria 1 veya ShadowsocksR sunucusunda ad sorguları çalışmaz, çünkü cihaz bu yöntemlerde çözümleyicilerine UDP ile sorar.

Reddedilenler: Hysteria 1 için `faketcp` ve `wechat-video`; `snowflake` köprüleri ve `proxy=` ya da `targets=` içeren her köprü satırı; ShadowTLS sürüm 1; sertifika denetimini kapatan profiller.

Açmadan önce Tor kurun: Debian, Ubuntu ve Raspberry Pi OS üzerinde (Tor Project deposundan) `apt install tor obfs4proxy`, Fedora üzerinde `dnf install tor obfs4`, macOS üzerinde `brew install tor obfs4proxy` veya `sudo port install tor`, Windows üzerinde Tor Expert Bundle paketini `C:\Program Files\Tor` klasörüne açın. MacPorts içinde `obfs4proxy` yoktur, bu yüzden orada yalnızca düz köprüler çalışır. `webtunnel` köprüleri `lyrebird` ister. Bir şey eksikse panel adımları gösterir. Tor'un başlaması üç dakikayı bulabilir.

<a id="test-status"></a>
## Test durumu

23 Aralık 2026 tarihindeki durum.

- DNS tüneli dışındaki tüm yeni yöntemler, tünel aygıtı kapalıyken Linux üzerinden, internetteki tek bir gerçek sunucuyla yapılan testi geçti. Web trafiğinde ve yöntemin taşıdığı durumlarda UDP'de geçtiler.
- Tor yalnızca bir `obfs4` köprüsüyle denendi.
- Bir telefon erişim noktasını Windows 11 üzerinde VLESS REALITY ve TUIC ile kullandı.
- Bir telefon erişim noktasını Raspberry Pi 5 üzerinde, internet ve erişim noktası 2,4 GHz'de dahili Wi-Fi üzerindeyken VLESS REALITY ile kullandı.

Denenmeyenler:

- Gerçek sunucuda DNS tüneli.
- Diğer yeni yöntemler erişim noktası üzerinden.
- Ticari bir sağlayıcı.
- `webtunnel` ve `meek_lite` köprüleri.
- Hız.
- Docker da çalıştıran bir bilgisayarda Caspian.
- Bu sürümle macOS erişim noktası.

Windows'ta Caspian hizmeti çökerse erişim noktası durur ve bilgisayar yeniden kendi internet bağlantısını kullanır.

## Protokoller ve aktarımlar

Bir paylaşım bağlantısı üç ayrı şeyi taşır ve onları ayrı tutmaya yardımcı olur:
proxy protokolü, onu taşıyan aktarım ve sarılmış şifreleme katmanı
bu ulaşımın etrafında. TLS ve VLESS bağlantısıyla WebSocket üzerinden bir VLESS bağlantısı
REALITY ile düz TCP üzerinden aynı türe ulaşan aynı protokoldür
sunucuya iki farklı yoldan. Farklı şekillerde başarısız olurlar.

Proxy protokolleri yukarıda listelenen şemalardır. VLESS en çok
bu belgedeki örneklerde kullanılmaktadır çünkü REALITY bunun için tasarlanmıştır. Hiçbir şey
cihazda buna özeldir. Ayrıştırıcı bir açıklama üretir,
`internal/xcfg`, bunun ve kutunun geri kalanının etrafında bir motor belgesi oluşturur
hangi protokolü taşıdığını bilmiyor.

Aktarımlar xray-core'dan gelir ve satıcı ayrıştırıcıda adlandırılır:

- `tcp`, `raw` olarak da yazılır
- `ws`, WebSocket için
- `httpupgrade`
- `xhttp`, daha önce SplitHTTP olarak adlandırılan protokol. Her iki yazım da ayrıştırılır
- `grpc`
- mKCP için `kcp` ve `mkcp`

`h2`, `http`, `h3` ve `quic` bu listede yok. Bu pinin motor versiyonu
bunları kaldırdık, dolayısıyla bağlantı isteyen bir bağlantı taşınmak yerine reddedildi ve
`internal/link`'deki `TestRemovedTransportsAreRefusedWithASentence` bunu tutar
yerinde reddetme.

Reddetmenin ne kadar iyi okunacağı, içerideki rotaya bağlıdır. Bunlardan birinin adını veren bir Clash belgesi
taşımayla ilgili ceza alır. `type=` parametresinde aynı aktarım
bir paylaşım bağlantısında genel olarak "yapıştırılan metindeki hiçbir şey proxy değildi
bağlantı bu kutunun anladığıdır", bu doğru ve yararsızdır.
`TestRemovedTransportInAURIIsReportedLessWell` bu farkı pinliyor, bu yüzden
sürprizden ziyade bilinen boşluk.

<a id="http2-and-http3-are-carried-under-a-different-name"></a>
### HTTP/2 ve HTTP/3 farklı bir ad altında taşınır

`type=h2` veya `type=quic`'nin reddedilmesi, kutunun bunları konuşamayacağı anlamına gelmez.
Bu, yazının taşındığı anlamına gelir. XHTTP her ikisinin de yerini aldı ve kendi HTTP'sini seçti.
aktarım adı yerine TLS ALPN'den alınan sürüm:

| ne istiyorsun | Ne yazmalı |
|---|---|
| QUIC olan HTTP/3 | `type=xhttp`, `security=tls`, `alpn=h3` ve `mode=stream-one` ile |
| HTTP/2 | `type=xhttp` ile `security=tls` ve tam olarak `h3` olmayan herhangi bir ALPN |
| QUIC, XHTTP'siz | altında QUIC olan ve `alpn=h3`'ye ihtiyaç duyan bir `hysteria2://` bağlantısı |

Anahtarlar motora dokunulmadan ulaşıyor: `internal/xcfg` giden sinyali şu şekilde taşıyor:
opak JSON ve hiçbir zaman kodunu çözmez, bu nedenle `alpn`, `mode`, `xmux` ve QUIC ayarlama
blok tam olarak yapıştırıldığı gibi gelir.

H3'ü mü alacağınızı yoksa sessizce başka bir şeyi mi alacağınızı dört ayrıntı belirler:

`alpn` tam olarak bir değer olmalı ve bu değer `h3` olmalıdır. Yazma
`alpn=h3,h2`, motor bir liste aldığından size hiçbir uyarı vermeden HTTP/2 verir
sürüm 2 için istek olarak başka herhangi bir uzunlukta. REALITY, HTTP/2'yi her zaman zorlar
mevcut olduğundan REALITY ve h3 birbirini dışlar ve onları eşleştirmek
bir hata yerine h2'siniz. `mode` açıkça ayarlanmalıdır çünkü
varsayılan olarak motor şekli `stream-one` yerine `packet-up` olarak çözümlenir
QUIC değişimi olarak adlar. Ve bölünmüş yükleme için `downloadSettings` ve
indirme `mode: stream-one` ile birlikte reddedildi; bu kombinasyonun ihtiyacı var
`stream-up`.

Kelime dağarcığında bir çarpışma açıkça belirtilmeye değer çünkü bir kelime gibi okunuyor
çelişki: `type=h3` reddedildi ve `alpn=h3` gerekli. Onlar
farklı alanlar. İlki artık var olmayan bir taşımanın adını verir; ikinci
TLS içinde müzakere edilen protokolü adlandırır.

Bu konfigürasyonlar kutu tarafından kabul edilir ve doğrulanır. Henüz yapmadılar
buradan canlı bir sunucuya yönlendirildiniz, bu nedenle satırı motorun satırı olarak değerlendirin
Bu projenin çalışmayı izlediği bir şey olmaktan ziyade yetenek.

Güvenlik katmanı `reality`, `tls` veya `none`'dir.

Her kombinasyon eşit derecede yararlı değildir. REALITY normalde düz renkle eşleştirilir
TCP, çünkü tüm yöntemi gerçek bir sitenin TLS anlaşmasını ödünç almaktır.
onu başka bir TLS katmanına sarmak asıl amacı boşa çıkarır. WebSocket, HTTP Yükseltme ve
XHTTP, denetleyen bir şeye sıradan web trafiği gibi görünmek için mevcuttur.
bağlantı kurarlar ve genellikle sıradan bir bağlantıyla aynı nedenden dolayı TLS ile eşleştirilirler.
web sitesi. `security=none`'ye sahip WebSocket, iki kez düşünülmesi gereken tek şekildir
hakkında. Telgraftaki düz metindir ve yalnızca başka bir şey olduğunda anlamlıdır
TLS'yi sonlandıran bir CDN gibi şifrelemeyi zaten sağlıyor
sunucu.

<a id="three-different-claims-kept-apart"></a>
### Üç farklı iddia birbirinden ayrı tutuldu

Aşağıdaki ayrım bu belgedeki en önemli şeydir. Okuyun
satırlardan önce sütun başlıkları.

| Talep | Neye dayanıyor | Değeri nedir? |
|---|---|---|
| Ayrıştırıcı bunu kabul eder | `internal/link` ve kararlı bir altın motor belgesi | Belge stabildir. Hiçbir şey çevrilmedi |
| Bayt taşır | `test/tunnel`, geri döngüde gerçek bir xray çekirdekli sunucu | Trafik protokol üzerinden taşındı. Çıkış IP'si yok, cihaz yok, internet yok |
| Baştan sona kanıtlandı | `test/hardware`, erişim noktasında gerçek bir telefon | Gerçek trafik kutudan ayrıldı ve çıkış adresi yakalanıp adlandırıldı |

<a id="what-has-carried-bytes-through-a-real-server"></a>
### Gerçek bir sunucu üzerinden baytları ne taşıdı?

`test/tunnel` tarafından eklendi. Ayrıştırıcının kabul ettiği her şema uçtan uca sürülür
Bu modülün kendi bağımlılığından oluşturulmuş gerçek bir xray-core örneğine karşı ve
`internal/engine`'nin kullandığı yükleyiciyle yüklendi. Müşteri tarafı ise
ürün yolu, değiştirilmemiş: `link.Parse`, ardından `xcfg.Build`, ardından
`engine.Engine.Start`. Hiçbir yapılandırma elle yazılmaz.

| protokol | ulaşım | güvenlik | bir HTTP isteği taşır |
|---|---|---|---|
| VLESS | TCP (ham) | hiçbiri | evet |
| VMess | TCP (ham) | hiçbiri | evet |
| Shadowsocks, aes-256-gcm | TCP (ham) | hiçbiri | evet |
| ÇORAP | TCP (ham) | hiçbiri | evet |
| Trojan | TCP (ham) | TLS, özet tarafından sabitlendi | evet |
| Hysteria2 ve `hy2` takma adı | HIZLI | TLS, özet tarafından sabitlendi | evet |
| NaiveProxy | HTTP/2 | TLS | evet |
| ShadowTLS v3 | tcp (raw) | TLS + Shadowsocks | evet |
| Mieru | tcp (raw) | Mieru | evet |
| Juicity | QUIC | TLS | evet |
| Hysteria 1 | QUIC | TLS | evet |
| ShadowsocksR | tcp (raw) | aes-256-ctr | evet |
| DNS tüneli (dnstt) | DNS / UDP | Noise | evet |
| Tor | tcp (raw) | Tor | evet |
| TUIC v5 | QUIC | TLS, özet tarafından sabitlendi | evet |
| AnyTLS | TCP (ham) | TLS, özet tarafından sabitlendi | evet |
| WireGuard | UDP | WireGuard | evet |
| AmneziaWG | UDP | AmneziaWG | evet |

Dört kontrol, tüneli atlayan bir isteğin geçmesini durdurur ve dördü de
düzyazıda iddia edilmek yerine koşun. Müşteriye asla nerede olduğu söylenmez.
Menşei `.invalid` adı ve tuzağın bağlantı noktasıdır ve ona verilir. isim
çözülemiyor ve makinede bir çözümleyici varsa paket bunu yüksek sesle söylüyor
yine de cevaplıyor. Kaynak, yalnızca isteğin nereye gönderildiğini değil, aynı zamanda isteğin nereye yönlendirildiğini de kontrol eder.
geldi. Tuzak kendi isabetlerini sayar ve tünellenmiş bir isteğin eklenmesi gerekir
hiçbiri. `TestEveryCarriageProofCanFail` ve
`TestTheProofRejectsARequestThatDidNotGoThroughTheTunnel` bunları yapan şeydir
niyetten ziyade kanıtları kontrol eder.

Her satırı dar anlamıyla okuyun. Bir satır yalnızca sütunlarında adı geçen taşıma ve güvenlik katmanını kapsar. Hiçbir satır REALITY'yi sınamaz; çünkü sunucu tarafı gerçek bir el sıkışma hedefi ister. Shadowsocks yalnızca aes-256-gcm ile sınanmıştır, çünkü 2022 şifreleri farklı bir kod yolu kullanır. VLESS'ten Hysteria2'ye kadar olan altı satır yalnızca bir TCP isteği taşır ve bunlarda UDP associate kapalıdır. Her şey loopback üzerindedir, bu yüzden çıkış IP'si kaydedilmez ve kaydedilemez.

Son dört satır daha yenidir ve yukarıdaki paragraftan farklıdır. TUIC, WireGuard ve AmneziaWG sunucuya UDP ile ulaşır ve dördü de UDP datagramlarıyla sınanmıştır. TUIC ve AnyTLS, xray-core ile değil, kendi kitaplıklarıyla kurulan sunuculara karşı çalışır.

TUIC v5 üstündeki sekiz satır en yenileridir. Mieru, Juicity, Hysteria 1 ve ShadowsocksR UDP datagramlarıyla da denenmiştir. DNS tüneli satırı herkese açık `dnstt` sunucusuna karşı çalışır. Tor satırı `tor` yerine geçen bir program kullanır; bu otomatik testte gerçek Tor çalıştırılmaz.

`TestEveryProtocolTheParserAcceptsIsDrivenEndToEnd` kabul edilen şemayı okur
`internal/link`'nin kaynağından liste çıkar, dolayısıyla başka bir şema eklenemez
burada satır olmadan.

<a id="what-has-actually-been-proven-on-hardware"></a>
### Donanımda gerçekte kanıtlanmış olan şey

Aşağıdaki tablo, yakalanan bir çıkış IP'si ile gerçek trafiğin geçtiği yerleri göstermektedir. o
ayrıştırıcının kabul ettiği şey değildir ve geri döngü paketinin taşıdığı şey değildir.

| protokol | ulaşım | güvenlik | baştan sona kanıtlanmış |
|---|---|---|---|
| VLESS | TCP (ham) | REALITY | evet, üç ayrı sunucuda |
| VLESS | ws (WebSocket) | hiçbiri artı VLESS Şifreleme | evet |
| VLESS | ws (WebSocket) | TLS | evet, CDN aracılığıyla |
| VLESS | httpyükseltme | TLS | evet, CDN aracılığıyla |
| VLESS | xhttp | TLS | evet |
| VLESS | tcp (raw) | REALITY | evet, telefonla Windows 11 ve Raspberry Pi 5 üzerinde; çıkış bilgisayarda denetlendi, 23 Aralık 2026 |
| TUIC v5 | QUIC | TLS | evet, telefonla Windows 11 erişim noktasında; çıkış sunucuydu, 23 Aralık 2026 |
| VMess, Trojan, Shadowsocks, ÇORAP, Hysteria2, AnyTLS, WireGuard, AmneziaWG, NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor, DNS | herhangi biri | herhangi biri | hayır |

Bunların her biri, sisteme bağlı gerçek bir telefonda gerçek bir tarayıcı çalıştırılarak kanıtlanmıştır.
sıcak nokta. Çıkış adresi iki bağımsız kaynaktan alındı ve eşleştirildi
yapılandırma adlarını sunucuya aktarın. Üç farklı sunucu kullanıldı ve
her biri farklı bir adres döndürdü, bu nedenle tekrarlanan veya önbelleğe alınan bir okuma yapılamaz
çalışan bir tünelle karıştırıldı.

23 Aralık 2026 tarihli iki satır, tek sunucuyla yapılan sonraki bir testten gelir ve yukarıdaki paragraf onları anlatmaz. Windows 11 üzerinde TUIC için telefondaki IP denetim sayfası ve bilgisayardaki denetim sunucuyu gösterdi. Windows 11 ve Raspberry Pi 5 üzerinde REALITY ile VLESS için çıkış adresi bilgisayarın kendisinde denetlendi ve telefon erişim noktası üzerinden çalıştı.

Kanıtlanmayan bir sıra bozulduğu iddiası değildir. Bu bir iddiadır ki
kimse uzak uçtan gelen bir paketi izlemedi, bu farklı bir şey
ve bu projenin kanıt olarak kabul ettiği tek şey. Motor belgelerinin her biri
aktarım IS'yi altın bir dosya olarak sabitlenmiş olarak üretir, dolayısıyla nasıl bir değişiklik yapılacağı
oluşan bir fark olarak görünür. Bu, belgenin sağlam olduğunu ve hiçbir şey söylemediğini kanıtlar
ulaşımın bağlanıp bağlanmayacağı hakkında.

<a id="why-a-row-with-no-transport-security-is-still-encrypted"></a>
### Aktarım güvenliği olmayan bir satır neden hâlâ şifreleniyor?

Yukarıdaki `security` sütunu, aktarımın ETRAFINA SARILI katmanla ilgilidir ve
`none` "şifreleme yok" anlamına gelmez. TLS olmadığı ve REALITY olmadığı anlamına gelir. O
Bu konuda kesin olmaya değer çünkü diğer şekilde okumak endişe verici olabilir
ve onu çok cömertçe okumak daha kötü olurdu.

VLESS tek başına şifreleme taşımaz. Bu, vatansız bir protokoldür ve
gizliliği sağlamak için altındaki katman, normalde REALITY veya
TLS. `security=none` ile WebSocket üzerinden bir VLESS bağlantısı ve başka hiçbir şey OLMAYACAKTIR
kablodaki düz metin ve her pakette çıkış adresi kanıtlanacak
yoldaki herhangi bir şey tarafından okunabiliyordu.

Bu satırı güvenli kılan, bağlantının içinde taşınan VLESS Şifrelemesidir.
`encryption=` parametresi. ML-KEM-768 adlı hibrit bir anahtar değişimidir.
VLESS katmanının kendisine uygulanan X25519 ile birleştirilmiş kuantum sonrası direnç
onun altında değil. Yani trafik şifrelenir ve şu şekilde şifrelenir:
Bugün onu kaydeden bir saldırgana karşı güvende kalmak için tasarlanmış bir şey ve
daha sonra bir kuantum bilgisayarı var. `encryption=none` VE'yi taşıyan bir bağlantı
`security=none`'de bunların ikisi de yok ve onu başka hiçbir şey şifrelemez.

Şifrelemesiz bir yapılandırma da çalışır: TLS, REALITY veya VLESS Encryption olmadan herkese açık bir sunucuya VLESS, herkese açık bir sunucuya SOCKS ve `none` şifresiyle ShadowsocksR. Panel, internet sağlayıcınızın ziyaret ettiğiniz sitelerin adlarını ve adreslerini görebileceği, yapılandırmadaki giriş bilgisini kopyalayabileceği ve HTTPS olmayan her sayfayı okuyabileceği uyarısını verir. TLS veya REALITY içeren bir yapılandırma isteyin. Böyle bir yapılandırmada sahte SNI ve TLS bölme reddedilir.

Bu, Gürültü Protokolü Çerçevesi DEĞİLDİR (noiseprotocol.org). Bunda hiçbir şey yok
cihazda, satıcının paylaşım bağlantısı ayrıştırıcısında veya motorda Gürültü uygular.
"Gürültü" kelimesi xray-core'un konfigürasyonunda alakasız bir şey için görünüyor,
Tel üzerindeki şeklini değiştirmek için trafiği rastgele baytlarla doldurmak
el sıkışma değil, kafa karıştırma. Bu satıra özelliğini veren şey
gizlilik VLESS Şifrelemedir ve adı önemlidir çünkü ikisi
farklı garantiler sağlar.

30.08.2026 tarihinde varsayılmak yerine ÖLÇÜLDÜ. Bu paket,
Alan alan giden. Ayrıştırıcının ürettiğini yeniden serileştirir ve
protokol ayarları opak bir damla gibi ilerler. Bu yüzden parametre
hayatta kalır. Hayatta kalmayı bırakırsa hiçbir şeyin kırılmamasının nedeni de budur: alan yok
eksik olacak, hiçbir tür değişmeyecek ve başka hiçbir test bunu fark etmeyecektir.
Tünel, tüm kontroller hala yeşilken, bir kullanıcının trafiğini açıkta taşıyordu.
`internal/link`'deki `TestVLESSEncryptionSurvivesIntoTheEngineDocument`,
koruma ve daha önce tam olarak bu sessiz düşüşe karşı başarısız olduğu izlendi
tutuldu.

<a id="a-certificate-name-that-did-not-match-and-the-client-side-fix"></a>
### Eşleşmeyen bir sertifika adı ve istemci tarafı düzeltmesi

Bir sonuç kaydedilmeye değer çünkü bu cihazın doğru bir şekilde arızalanmasıdır.
kağıt üzerinde çalışmayı reddediyor. Sunucunun kendi adresine işaret eden iki yapılandırma
önünde CDN'nin TLS adını taşırken. Motor şunları bildirdi:

```
transport/internet/httpupgrade: failed to dial request ...
  tls: failed to verify certificate: x509: certificate is valid for
  <the apex>, not <the cdn subdomain>
```

Bu, istenen adla gerçekten eşleşmeyen bir sertifikadır ve
bunu reddetmek istediğiniz davranıştır. Bunu kabul etmek, tünelin
herhangi bir sertifikaya sahip herhangi bir şey tarafından sonlandırılabilir.

Hem nedeni hem de çözümü istemci tarafındadır ve sunucuda herhangi bir değişiklik yapılmaz.
ihtiyaç vardı. Bir paylaşım bağlantısı, insanların eşleşmesi ve eşleştirmesi gerektiğini düşündüğü iki adı taşır
değil:

```
sni   the name TLS validates the certificate against
host  the name the server routes the request on, an HTTP header
```

Arızalı bağlantılar HER İKİSİNDE de CDN'nin adını taşıyordu. Çalışan CDN aracılığıyla,
çünkü CDN bunun için bir sertifikaya sahiptir. Doğrudan orijine işaret etti
olamaz, çünkü kaynak yalnızca tepe noktası için bir sertifikaya sahiptir. `sni`'yi şu şekilde ayarlayın:
sertifikanın gerçekte taşıdığı adı girin ve adı `host` olarak bırakın.
sunucu rotaları:

```
sni=example.com          host=cdn.example.com
```

30.08.2026'DA ÖLÇÜLDÜ. Sertifika hatası nedeniyle başarısız olan iki bağlantı
yukarıda her ikisi de bu tek değişiklikten sonra birbirine bağlandı. Çıkış adresleri şuradan ele geçirildi:
iki bağımsız kaynak ve kendi sunucularıyla eşleştirilmiş, DNS sızıntısı ve
başarısızlıkla kapatılan kontroller aynı çalıştırmada geçildi.

Dolayısıyla, bir aktarım yalnızca doğrudan orijine yönlendirildiğinde başarısız olursa, `sni` ile karşılaştırın
şüphelenmeden önce menşe belgesinin konu alternatif adlarına karşı
taşıma. `openssl s_client -connect <address>:443 -servername <name>`
sunucunun gerçekte ne sunduğunu yazdırır.

<a id="the-panel-takes-a-pasted-link-and-not-an-image"></a>
### Panel, bir resmi değil, yapıştırılan bir bağlantıyı alır

Bir QR görüntüsünün bırakılması tasarım bölümü 5.2'de açıklanmaktadır ve **değildir.
uygulandı**. `internal/panel/qr` yalnızca bir kodlayıcıdır ve içinde işleyici yoktur.
`internal/panel` çok parçalı bir yüklemeyi okur. Panelin ürettiği QR kodu:
bir telefonun erişim noktasına katılmak için taradığı. [`internal/panel/view.go`](https://github.com/Iman/caspian/blob/main/internal/panel/view.go) onu inşa ediyor
`qr.Encode` ve `qr.WiFiJoin` ile görüntü kitaplığı ve uzaktan hizmet sağlanmaz
dahil.



[İngilizce: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr#http2-and-http3-are-carried-under-a-different-name) | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports#protocols-and-transports) | [Kodlar: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#http2-and-http3-are-carried-under-a-different-name) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa#protocols-and-transports) | [Rusça: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#http2-and-http3-are-carried-under-a-different-name) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#protocols-and-transports) | [Kaynak: HTTP/2, HTTP/3](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#http2-and-http3-are-carried-under-a-different-name) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh#protocols-and-transports)

<!-- Caspian guide navigation -->

Caspian kılavuzları: [kurulum ve desteklenen protokoller](https://github.com/Iman/caspian/wiki/Home.tr) · [DPI'yı aşmak için SNI sahtekarlığı: kurulum ve sınırlar](https://github.com/Iman/caspian/wiki/SNI-Spoofing.tr).


<!-- English-source-sha256: 5733355af3ab7936493ea5cf33e5354889499939f0d24fbb108c3982a6de291f -->
