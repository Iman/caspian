<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Third-Party-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Third-Party-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Third-Party-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Third-Party-Credits.tr) | [اردو](https://github.com/Iman/caspian/wiki/Third-Party-Credits.ur)

</div>

<a id="third-party-code-and-credits"></a>
# Сторонний код и благодарности

В файле [NOTICE](https://github.com/Iman/caspian/blob/main/NOTICE) перечислены связанные с Caspian библиотеки и файлы, входящие в дистрибутивы. Каждый сторонний компонент сохраняет свою лицензию. Условия AGPL проекта Caspian не заменяют уведомления этих компонентов.

<a id="sni-spoofing"></a>
## Подмена SNI

Основной код и идея взяты из **[patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing)**. Caspian проверял коммит `13b78cf7e073f38d9cadcff542faf4a00b0a6de2`. Шаблон ClientHello и алгоритм приветствия легли в основу `internal/snispoof`. Изменения Caspian добавляют интеграцию с Go, проверку данных, владение соединениями, ограничения ресурсов, откат и тесты.

Производные файлы исходного кода сохраняют уведомления GPL-3.0-only. Полный [текст лицензии GPL исходного проекта](https://github.com/Iman/caspian/blob/main/third_party/sni-spoofing/LICENSE.txt) и [указание авторства](https://github.com/Iman/caspian/blob/main/third_party/sni-spoofing/README.md) остаются в репозитории. Раздел 13 GPLv3 разрешает объединение с кодом под AGPLv3, при этом каждая часть сохраняет свои условия. Распространители обязаны сохранять уведомления, помечать изменения и предоставлять соответствующий исходный код по применимым лицензиям. Благодарность не означает одобрения со стороны авторов исходного проекта.

В Windows x64 используется **[WinDivert](https://github.com/basil00/WinDivert/tree/v2.2.2)**, авторы - Basil (basil00) и участники проекта. Из его двойной лицензии Caspian выбирает LGPL-3.0. Установщик содержит неизменённые драйвер и DLL, полный комплект лицензий, указание авторства и архив исходного кода v2.2.2. См. [сведения о распространении WinDivert](https://github.com/Iman/caspian/blob/main/third_party/windivert/README.md). Windows ARM64 не содержит WinDivert и не может использовать эту функцию SNI.

<a id="ideas-and-acknowledgements"></a>
## Идеи и благодарности

Caspian также благодарит авторов и участников этих проектов за идеи и сравнения реализаций, которые помогли в работе над SNI. Их код и исполняемые файлы в состав программы не входят.

| Проект | Проверенная ревизия | Лицензия и использование |
| --- | --- | --- |
| [selfishblackberry177/sni-spoof](https://github.com/selfishblackberry177/sni-spoof) | `a0d68c6627e0898cf13176e322420743f69d894f` | Файл лицензии не найден; только сравнение |
| [ValdikSS/GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI) | `f593a276f9ec753889f80208c6a7c5cf455df94a` | Apache-2.0; источник подходов |
| [bol-van/zapret](https://github.com/bol-van/zapret) | `87e058624c72863db53bdaf7fb6f16576dddb6ab` | MIT; источник подходов и способов диагностики |
| [Floxu1/UAC-SNI-Spoofer-Android](https://github.com/Floxu1/UAC-SNI-Spoofer-Android) | `c68e350f5f9e9cff308c289db261d7c5d034efa2` | Лицензия приложения в корне проекта не найдена; только идеи |
| [therealaleph/sni-spoofing-rust](https://github.com/therealaleph/sni-spoofing-rust) | `d2956025c31d96f0f0a341af4f1a8eda204857c7` | Заявлена MIT; происхождение шаблона под GPL требует уточнения; код не копировался |

<a id="other-distributed-components"></a>
## Другие распространяемые компоненты

[Разбор ссылок](https://github.com/Iman/caspian/blob/main/third_party/libxray-share/LICENSE) сохраняет лицензию MIT. Установщики для Windows содержат также официальные исполняемые файлы Wintun и автономные вспомогательные программы .NET. Их уведомления находятся в [third_party](https://github.com/Iman/caspian/blob/main/third_party) и устанавливаются рядом с приложением. Привязка Wintun для Go - это зависимость времени выполнения в Windows под лицензией MIT.

Способы подключения, добавленные в v0.3.0, используют перечисленные источники. В [полном списке](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md) указаны версия и авторские права каждого.

- WireGuard: [wireguard-go](https://github.com/WireGuard/wireguard-go) (MIT)
- AmneziaWG: [amneziawg-go](https://github.com/amnezia-vpn/amneziawg-go) (MIT)
- TUIC v5, Hysteria 1: [sing-quic](https://github.com/sagernet/sing-quic), [sing](https://github.com/sagernet/sing) (GPL-3.0-or-later)
- AnyTLS: [sing-anytls](https://github.com/anytls/sing-anytls) (GPL-3.0-or-later)
- ShadowTLS: [sing-shadowtls](https://github.com/sagernet/sing-shadowtls), [sing-shadowsocks](https://github.com/sagernet/sing-shadowsocks) (GPL-3.0-or-later)
- Mieru: [mieru](https://github.com/enfein/mieru) (GPL-3.0-or-later)
- ShadowsocksR: [mihomo](https://github.com/MetaCubeX/mihomo) (GPL-3.0)
- DNS (dnstt, VayDNS): [VayDNS](https://github.com/net2share/vaydns) (CC0-1.0)
- Juicity: части адаптированы из [juicity](https://github.com/juicity/juicity) и [daeuniverse/outbound](https://github.com/daeuniverse/outbound) (AGPL-3.0)
- NaiveProxy: собственный код Caspian по открытому описанию [naiveproxy](https://github.com/klzgrad/naiveproxy)
- Tor: не входит в состав программы. Вы устанавливаете его сами.

<!-- Caspian guide navigation -->

Руководства Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).

<!-- English-source-sha256: e0ffa8423ab28bef91c85065291feb03af19adac9e0cbc0472ee3331c835151a -->
