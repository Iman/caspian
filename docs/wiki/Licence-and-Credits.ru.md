<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur)

</div>

<a id="licence-and-credits"></a>
# Лицензия и используемые проекты

[Вики Caspian](https://github.com/Iman/caspian/wiki/Home.ru)

> Это руководство взято из прежнего README. Даты измерений сохранены. Перенос документации не означает, что проведён новый тест.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="licence"></a>
## Лицензия

AGPL-3.0-or-later с тремя дополнительными условиями по разделу 7. Все три относятся к видам, которые разрешает раздел 7, и ни одно не ограничивает то, что вы можете делать с программой: сохраняйте уведомление об авторских правах, это указание авторства и видимую ссылку на проект Caspian в любом пользовательском интерфейсе; помечайте свою версию как изменённую, если вы её изменяете; и не используйте имена авторов или название проекта для рекламы, в том числе для сбора пожертвований, спонсорской помощи или грантов от этих имён. Полный текст лицензии находится в [`LICENSE`](https://github.com/Iman/caspian/blob/main/LICENSE), а условия - в [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE).

Третье условие ограничивает использование ИМЁН и ничего больше. Вы по-прежнему вправе запускать, изучать, изменять и распространять программу по AGPL для любой цели, в том числе коммерческой. Чего нельзя делать, так это собирать деньги от имени авторов.

Выбрана AGPL, а не GPL, потому что эту программу обычно используют как службу, к которой подключаются другие люди, и раздел 13 закрывает пробел, который оставляет обычная GPL. Разрешительная лицензия не подходит, потому что исполняемый файл статически связан с кодом под GPL версии 3: `github.com/enfein/mieru`, `github.com/metacubex/mihomo`, `github.com/sagernet/sing`, `github.com/sagernet/sing-quic` и `github.com/anytls/sing-anytls`. Поэтому объединённое произведение должно распространяться на условиях семейства GPL, а MIT и Apache-2.0 для него недоступны. Новые методы и форматы появились в v0.3.0.

<a id="built-on"></a>
## Что лежит в основе

Caspian - это небольшой объём кода вокруг чужой работы. Движок - xray-core, а разбор ссылок взят у XTLS. Ни один из этих проектов не поддерживает данный проект; они названы здесь, потому что это их работа.

| Проект | Лицензия | Что делает здесь |
|---|---|---|
| [xray-core](https://github.com/xtls/xray-core) | MPL-2.0 | Движок прокси, встроен в тот же процесс, а не запускается отдельной программой |
| [libXray](https://github.com/XTLS/libXray) | MIT | Разбор ссылок, копия в `third_party/libxray-share/` |
| [REALITY](https://github.com/xtls/reality) | MPL-2.0 | Транспорт с маскировкой под TLS |
| [uTLS](https://github.com/refraction-networking/utls) | BSD-3-Clause | Имитация отпечатков TLS |
| [quic-go](https://github.com/apernet/quic-go) | MIT | Реализация QUIC, на которой работает Hysteria2 |
| [sing](https://github.com/sagernet/sing), [sing-quic](https://github.com/sagernet/sing-quic), [sing-anytls](https://github.com/anytls/sing-anytls) | GPL-3.0-or-later | TUIC v5, Hysteria 1 и AnyTLS, а также причина, по которой у проекта копилефт-лицензия |
| [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) | MIT | AmneziaWG |
| [wireguard-go](https://github.com/WireGuard/wireguard-go) | MIT | WireGuard |
| [Go](https://go.dev/) | BSD-3-Clause | Среда выполнения и стандартная библиотека Go внутри программы |
| [quic-go (sagernet)](https://github.com/SagerNet/quic-go) | MIT | Реализация QUIC, на которой работает TUIC |
| [mieru](https://github.com/enfein/mieru) | GPL-3.0-or-later | Mieru |
| [mihomo](https://github.com/MetaCubeX/mihomo) | GPL-3.0 | ShadowsocksR |
| [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) | GPL-3.0-or-later | ShadowTLS |
| [vaydns](https://github.com/net2share/vaydns) | CC0-1.0 | DNS (dnstt, VayDNS) |
| [kcp-go](https://github.com/xtaci/kcp-go), [smux](https://github.com/xtaci/smux) | MIT | DNS (dnstt, VayDNS) |
| [juicity](https://github.com/juicity/juicity) v0.5.0, Copyright (c) 2023 juicity | AGPL-3.0 | Juicity |
| [daeuniverse/outbound](https://github.com/daeuniverse/outbound) c607702d1c85, Copyright (c) 2022-2024 daeuniverse Organization | AGPL-3.0 | Juicity |
| [netlink](https://github.com/vishvananda/netlink) | Apache-2.0 | Интерфейсы, адреса и маршруты |
| [miekg/dns](https://github.com/miekg/dns) | BSD-3-Clause | Обработка сообщений DNS |
| [gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause | Транспорт WebSocket |
| [Wintun](https://www.wintun.net/) | Wintun Prebuilt Binaries License | Подписанный драйвер туннеля `wintun.dll` в Windows |
| [.NET runtime and Windows Forms](https://github.com/dotnet/runtime) | MIT; некоторые файлы - .NET Library License | Среда выполнения автономной вспомогательной программы и приложения в области уведомлений для Windows |
| `System.ServiceProcess.ServiceController` | MIT | Управление службами Windows из `CaspianControl.exe` |

Установка для Windows содержит `wintun.dll`. Сборка с SNI для Windows x64 содержит также WinDivert. Caspian распространяет официальный подписанный исполняемый файл Wintun 0.14.1 без изменений. Его лицензия находится в [`third_party/wintun/PREBUILT-BINARIES-LICENSE.txt`](https://github.com/Iman/caspian/blob/main/third_party/wintun/PREBUILT-BINARIES-LICENSE.txt) и при установке копируется в `C:\Program Files\Caspian\WINTUN-LICENSE.txt`.

`caspian-tethering.exe` и `CaspianControl.exe` - автономные программы .NET. Их компоненты .NET находятся внутри исполняемых файлов, а не рядом в виде отдельных DLL. Лицензия и уведомления .NET находятся в `third_party/dotnet/`. Вспомогательная программа Mobile Hotspot, `caspian-tethering.exe`, устанавливается вместе с Caspian и содержит `Microsoft.Windows.SDK.NET.dll` и `WinRT.Runtime.dll` из проекции Windows SDK. Условия Microsoft для этих файлов разрешают распространять их в составе программы.

Полные тексты лицензий находятся в файле `THIRD-PARTY-LICENSES.txt`. В Windows он устанавливается вместе с `LICENSE.txt` и `NOTICE.txt` в `C:\Program Files\Caspian`. На образе диска macOS есть те же три файла, а внутри `Caspian.app` они лежат в `Contents/Resources`. В Linux установщик записывает `LICENSE`, `NOTICE` и `THIRD-PARTY-LICENSES.txt` в `/usr/local/share/doc/caspian/`, а `caspian licenses` выводит эти тексты.

Код Juicity, адаптированный из других проектов, в файле `internal/outbound/juicity/juicity.go` распространяется по AGPL-3.0-only. Вспомогательная программа точки доступа `caspian-tethering` имеет дополнительное разрешение по разделу 7 AGPL для файлов `Microsoft.Windows.SDK.NET.dll` и `WinRT.Runtime.dll`, на которые по-прежнему распространяются условия Microsoft.

Кроме того, на компьютере нужны `hostapd`, `dnsmasq`, `nftables`, `iw` и `iproute2`. Они запускаются как отдельные программы, а не связываются с Caspian, поэтому их лицензии не влияют на его лицензию, но без них программа не работает.

Полный перечень - в [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE): каждый модуль в исполняемом файле, лицензия, прочитанная из его собственного файла лицензии, и обоснование совместимости.

<!-- SNI upstream credits -->

Благодарности за подмену SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0), а также WinDivert (LGPL-3.0) в Windows x64.
[Сторонние лицензии, версии исходного кода и благодарности](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<a id="sni-idea-acknowledgements"></a>
## Благодарности за идеи SNI

Caspian также благодарит авторов и участников этих проектов за идеи и сравнения реализаций, которые помогли в работе над SNI. Их код и исполняемые файлы в состав программы не входят.

- [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof): сравнение перенаправления SNI на Go.
- [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust): сравнение реализации SNI на Rust и её возможностей.
- [bol-van/zapret](https://github.com/bol-van/zapret): подходы к обходу DPI и диагностика.
- [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI): подходы к обходу DPI.
- [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android): идеи интеграции SNI в Android.

Адаптированный код сохраняет лицензию и уведомления исходного проекта. Благодарность за идею не даёт разрешения копировать код и не означает одобрения. Проверенные версии, лицензии и объём использования указаны в разделе [о стороннем коде и благодарностях](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ru).

<!-- Caspian guide navigation -->

Руководства Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).

[WinDivert, Basil (basil00)](https://github.com/basil00/WinDivert/tree/v2.2.2): Windows x64, LGPL-3.0.

<!-- English-source-sha256: e0b8888795b2f111168e7ff666d10a0a8e852355f6c8df8d114344aa753f2f75 -->
