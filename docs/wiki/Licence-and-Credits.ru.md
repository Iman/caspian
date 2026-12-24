<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur)

</div>

<a id="licence-and-credits"></a>
# Лицензия и кредиты



[Caspian вики](https://github.com/Iman/caspian/wiki/Home.ru)

> Это руководство взято из существующего README. Его измерения сохраняют свои первоначальные даты; этот шаг документации не сообщает о новом тестовом запуске.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="licence"></a>
## Лицензия

AGPL-3.0-or-later, с тремя дополнительными условиями в разделе 7. Все три имеют
раздел 7 разрешает и не ограничивает то, что вы можете делать с программным обеспечением:
сохранить уведомление об авторских правах, указание авторства и видимую ссылку на
проект Caspian в любом пользовательском интерфейсе; отметьте свою версию как измененную, если вы
изменить его; и не используйте имена авторов или имена проектов в рекламных целях,
что включает в себя сбор пожертвований, спонсорства или грантов на эти имена.
полный текст находится в [`LICENSE`](https://github.com/Iman/caspian/blob/main/LICENSE), а условия — в [`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE).

Этот третий термин ограничивает использование ИМЕН и ничего больше. Вы остаетесь свободными
запускать, изучать, изменять и распространять программное обеспечение в соответствии с AGPL для любого
цели, в том числе коммерческой. Чего вы не можете делать, так это собирать деньги в
имя авторов.

Выбрана AGPL, а не GPL, потому что эту программу обычно запускают как службу, к которой подключаются другие люди, и раздел 13 закрывает пробел, который оставляет обычная GPL. Разрешительная лицензия невозможна, потому что исполняемый файл статически связывает код GPL-3.0: `github.com/enfein/mieru`, `github.com/metacubex/mihomo`, `github.com/sagernet/sing`, `github.com/sagernet/sing-quic` и `github.com/anytls/sing-anytls`. Поэтому объединённое произведение должно распространяться на условиях семейства GPL, а MIT или Apache-2.0 для него недоступны. Новые методы и форматы есть в v0.3.0.

<a id="built-on"></a>
## Построен на

Caspian — это небольшое количество кода вокруг работы других людей. Двигатель
xray-core, а анализатор общих ссылок — XTLS. Ни один проект этого не поддерживает
один; им доверяют, потому что это их работа.

| Проект | Лицензия | Что он здесь делает |
|---|---|---|
| [xray-core](https://github.com/xtls/xray-core) | MPL-2.0 | Прокси-движок, связанный внутри процесса, а не запускаемый как отдельная программа. |
| [libXray](https://github.com/XTLS/libXray) | MIT | Анализатор общих ссылок, поставляемый под номером `third_party/libxray-share/`. |
| [REALITY](https://github.com/xtls/reality) | MPL-2.0 | Камуфляжный транспорт TLS |
| [uTLS](https://github.com/refraction-networking/utls) | BSD-3-Clause | Имитация отпечатков пальцев TLS |
| [quic-go](https://github.com/apernet/quic-go) | MIT | Стек QUIC Hysteria2 работает на |
| [sing](https://github.com/sagernet/sing), [sing-quic](https://github.com/sagernet/sing-quic), [sing-anytls](https://github.com/anytls/sing-anytls) | GPL-3.0-or-later | TUIC v5, Hysteria 1 и AnyTLS, а также причина, по которой проект распространяется на условиях копилефта |
| [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) | MIT | AmneziaWG |
| [wireguard-go](https://github.com/WireGuard/wireguard-go) | MIT | WireGuard |
| [Go](https://go.dev/) | BSD-3-Clause | Среда выполнения и стандартная библиотека Go внутри программы |
| [quic-go (sagernet)](https://github.com/SagerNet/quic-go) | MIT | Стек QUIC, на котором работает TUIC |
| [mieru](https://github.com/enfein/mieru) | GPL-3.0-or-later | Mieru |
| [mihomo](https://github.com/MetaCubeX/mihomo) | GPL-3.0 | ShadowsocksR |
| [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) | GPL-3.0-or-later | ShadowTLS |
| [vaydns](https://github.com/net2share/vaydns) | CC0-1.0 | DNS (dnstt, VayDNS) |
| [kcp-go](https://github.com/xtaci/kcp-go), [smux](https://github.com/xtaci/smux) | MIT | DNS (dnstt, VayDNS) |
| [juicity](https://github.com/juicity/juicity) v0.5.0, Copyright (c) 2023 juicity | AGPL-3.0 | Juicity |
| [daeuniverse/outbound](https://github.com/daeuniverse/outbound) c607702d1c85, Copyright (c) 2022-2024 daeuniverse Organization | AGPL-3.0 | Juicity |
| [netlink](https://github.com/vishvananda/netlink) | Apache-2.0 | Интерфейсы, адреса и маршруты |
| [miekg/dns](https://github.com/miekg/dns) | BSD-3-Clause | обработка DNS-сообщений |
| [gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause | Транспорт WebSocket |
| [Wintun](https://www.wintun.net/) | Лицензия на готовые двоичные файлы Wintun | Подписанный драйвер туннеля `wintun.dll` в Windows. |
| [Среда выполнения .NET и Windows Forms](https://github.com/dotnet/runtime) | MIT; некоторые файлы: .NET Library License | Автономный помощник Windows и среда выполнения приложений в трее |
| `System.ServiceProcess.ServiceController` | MIT | Управление службами Windows из `CaspianControl.exe` |

Установка Windows включает `wintun.dll`. Сборка SNI также включает WinDivert для Windows x64.
Caspian распространяет официальный подписанный бинарный файл Wintun 0.14.1 без изменений.
Его лицензия находится в
[`third_party/wintun/PREBUILT-BINARIES-LICENSE.txt`](https://github.com/Iman/caspian/blob/main/third_party/wintun/PREBUILT-BINARIES-LICENSE.txt) и копируется в
`C:\Program Files\Caspian\WINTUN-LICENSE.txt` во время установки.

`caspian-tethering.exe` и `CaspianControl.exe` являются автономными .NET.
программы. Их .NET-компоненты находятся внутри исполняемых файлов, а не рядом с ними.
их как дополнительные DLL. Лицензия .NET и уведомления находятся в `third_party/dotnet/`.
Вспомогательная программа Mobile Hotspot, `caspian-tethering.exe`, устанавливается вместе с Caspian и содержит `Microsoft.Windows.SDK.NET.dll` и `WinRT.Runtime.dll` из проекции Windows SDK. Условия Microsoft для этих файлов разрешают распространять их в составе программы.

Также необходимы `hostapd`, `dnsmasq`, `nftables`, `iw` и `iproute2` на
машина. Они запускаются как отдельные программы, а не связаны друг с другом, поэтому их
лицензии на это не влияют, но без них устройство ничто.

[`NOTICE`](https://github.com/Iman/caspian/blob/main/NOTICE) содержит полную запись: каждый модуль в двоичном виде, лицензия прочитана.
из собственного файла лицензии и соображений совместимости.



<!-- SNI upstream credits -->

Кредиты на подмену SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0) с WinDivert (LGPL-3.0) в Windows x64.
[Сторонние лицензии, исходные версии и авторство](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<a id="sni-idea-acknowledgements"></a>
## Благодарность за идею SNI

Компания «Caspian» также благодарит авторов и участников этих проектов за идеи и сравнения реализаций, которые послужили основой для работы над SNI.
Их код и исполняемые файлы не включены в комплект.

- [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof): Сравнение пересылки Go SNI.
- [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust): реализация Rust SNI и сравнение функций.
- [bol-van/zapret](https://github.com/bol-van/zapret): стратегии и диагностика обхода DPI.
- [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI): Стратегии обхода DPI.
- [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android): Идеи интеграции Android SNI.

Адаптированный код сохраняет свою исходную лицензию и уведомления.
Благодарность за идею не дает разрешения на копирование кода и не подразумевает одобрения.
См. [сторонние кредиты](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ru) для ознакомления с проверенными версиями, лицензиями и областью использования.

<!-- Caspian guide navigation -->

Путеводители по Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [Подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).

[WinDivert, Василий (basil00)](https://github.com/basil00/WinDivert/tree/v2.2.2): Windows x64, LGPL-3.0.


<!-- English-source-sha256: d3a47b6fef2aa3d7874f3899d58adc0e943572d8c9c51d5ca85be930ef518ded -->
