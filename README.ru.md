# Caspian-BYOC

[**Скачать последнюю версию**](https://github.com/Iman/caspian/releases/latest) | [**Открыть вики**](https://github.com/Iman/caspian/wiki/Home.ru)

<div dir="ltr" align="left">

[English](README.md) | [فارسی](README.fa.md) | [Русский](README.ru.md) | [中文](README.zh.md) | [العربية](https://github.com/Iman/caspian/wiki/Home.ar) | [اردو](https://github.com/Iman/caspian/wiki/Home.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Home.tr)

</div>

<div dir="ltr" align="left">

[![ci](https://github.com/Iman/caspian/actions/workflows/ci.yml/badge.svg)](https://github.com/Iman/caspian/actions/workflows/ci.yml) [![release](https://img.shields.io/github/v/release/Iman/caspian?label=release)](https://github.com/Iman/caspian/releases/latest) [![licence AGPL-3.0-or-later](https://img.shields.io/badge/licence-AGPL--3.0--or--later-blue)](LICENSE) [![platform Windows, macOS, Raspberry Pi and Linux](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Raspberry%20Pi%20%7C%20Linux-blue)](https://github.com/Iman/caspian/releases/latest) [![container](https://img.shields.io/badge/ghcr.io-caspian-blue)](https://github.com/Iman/caspian/pkgs/container/caspian) [![CodeQL](https://github.com/Iman/caspian/actions/workflows/codeql.yml/badge.svg)](https://github.com/Iman/caspian/actions/workflows/codeql.yml) [![downloads](https://img.shields.io/github/downloads/Iman/caspian/total)](https://github.com/Iman/caspian/releases/latest) [![website](https://img.shields.io/website?url=https%3A%2F%2Fiman.github.io%2Fcaspian%2F)](https://iman.github.io/caspian/) [![Ask DeepWiki](https://img.shields.io/badge/Ask-DeepWiki-blue)](https://deepwiki.com/Iman/caspian)

</div>

Caspian создаёт одну точку доступа Wi-Fi для всех устройств в доме. Это программа для Windows, macOS, Linux, Raspberry Pi и Orange Pi Zero. Все устройства в этой точке доступа выходят в интернет через ваш прокси-сервер.

![Ваши устройства подключаются к Wi-Fi этой коробки. Коробка соединяется по вставленному вами конфигу и туннелирует всё на ваш собственный сервер за границей, поэтому домашний роутер и интернет-провайдер видят одно зашифрованное соединение с одним адресом, а не то, что вы открываете.](docs/images/flow-ru.svg)

## Содержание

1. [Описание](#описание)
2. [Требования](#требования)
3. [Подключите оборудование](#подключите-оборудование)
4. [Установка Caspian](#установка-caspian)
5. [Работа с Caspian](#работа-с-caspian)
6. [Способы подключения](#способы-подключения)
7. [Форматы конфигов](#форматы-конфигов)
8. [Средства против DPI](#средства-против-dpi)
9. [Ограничения](#ограничения)
10. [Результаты тестов](#результаты-тестов)
11. [Удаление](#удаление)
12. [Руководства](#руководства)
13. [Сообщить о проблеме](#сообщить-о-проблеме)
14. [Лицензия](#лицензия)
15. [История звёзд](#история-звёзд)

## Описание

Вы устанавливаете Caspian на один компьютер. Остальным устройствам не нужны VPN-приложение или конфиг. Можно подключить такие устройства:

- Телефоны и планшеты
- Смарт-телевизоры и ТВ-приставки
- Игровые приставки
- Ноутбуки
- Бытовую технику с Wi-Fi

Вы вставляете свой конфиг в панель Caspian. BYOC означает «принесите свой конфиг». Caspian не предоставляет конфиги и серверы.

Если конфиг перестал работать, вы заменяете его в одном месте. Другие устройства менять не нужно.

Если туннель останавливается, Caspian блокирует трафик из точки доступа. Он не отправляет этот трафик напрямую в интернет.

Панель доступна на английском и персидском языках. В Caspian нет учётных записей и телеметрии. Панель получает данные из интернета только тогда, когда вы нажимаете кнопку обновления (Refresh) у сохранённого адреса подписки.

![Панель Caspian в подключённом состоянии. Показана английская версия панели, русского снимка нет.](docs/images/panel-en.png)

Этот снимок экрана сделан 3 сентября 2026 года на Raspberry Pi 5. Показана английская версия панели. Пароль сети, имя конфига и адрес сервера заменены. Код подключения размыт.

![Caspian Control в Windows](docs/images/caspian-control-windows.png)

![Caspian Control в macOS](docs/images/caspian-control-macos.png)

## Требования

| Система | Версия | Процессор |
|---|---|---|
| Windows | Windows 10 версии 2004 или новее, Windows 11 | x64, ARM64 |
| macOS | 13 или новее | Intel, Apple silicon |
| Linux и Raspberry Pi | systemd 240 или новее | x86-64, ARM64, ARMv7, ARMv6 |

Вам также понадобятся:

- Подключение к интернету
- Адаптер Wi-Fi, который может создать точку доступа
- Конфиг от вашего поставщика

Минимальный объём памяти и скорость процессора не измерены.

Для Windows 7 используйте виртуальную машину с Linux. Прочитайте [Caspian в Windows 7 (English)](docs/WINDOWS-7.md) ([فارسی](docs/WINDOWS-7.fa.md)). Эта процедура не проверена на компьютере с Windows 7.

## Подключите оборудование

Подключите компьютер к роутеру кабелем Ethernet. Для точки доступа используйте встроенный Wi-Fi. Для большинства компьютеров это лучшая схема для начала.

На схеме [1] означает ваш роутер, [2] - компьютер с Caspian, [3] - ваше устройство.

```text
A  [1] --ETH--> [2] --built-in Wi-Fi--> [3]
B  [1] --ETH--> [2] --USB Wi-Fi-------> [3]
C  [1] --Wi-Fi A--> [2] --Wi-Fi B----> [3]
D  [1] --Wi-Fi--> [2: one radio] --Wi-Fi--> [3]
```

| Схема | Linux и Raspberry Pi | macOS |
|---|---|---|
| A. Вход по Ethernet, выход через встроенный Wi-Fi | Поддерживается, если драйвер может создать точку доступа | Поддерживается |
| B. Вход по Ethernet, выход через USB Wi-Fi | Поддерживается, если драйвер поддерживает режим точки доступа (AP) | Не поддерживается |
| C. Два адаптера Wi-Fi | Поддерживается, если адаптер B поддерживает режим AP | С USB Wi-Fi не поддерживается |
| D. Один адаптер Wi-Fi для обоих соединений | Поддерживается, если драйвер может выполнять обе задачи одновременно | Не поддерживается |

В Windows адаптер Wi-Fi должен поддерживать Mobile Hotspot.

Адаптер Wi-Fi, который может подключаться к сети, не всегда может создать точку доступа. В Linux команда `caspian check` показывает, может ли адаптер это делать.

## Установка Caspian

### Windows и macOS

1. Откройте [последний релиз](https://github.com/Iman/caspian/releases/latest).
2. Скачайте файл для вашей системы.
3. Сравните контрольную сумму файла с `SHA256SUMS`.
4. Выполните шаги из руководства для [Windows](https://github.com/Iman/caspian/wiki/Install-Windows.ru) или [macOS](https://github.com/Iman/caspian/wiki/Install-macOS.ru).

### Linux и Raspberry Pi

1. Выполните эту команду:

       sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/install.sh)"

2. Запишите адрес панели и первый пароль, которые покажет установщик.

Чтобы собрать приложение для Windows из исходного кода, прочитайте [инструкции по сборке для Windows (English)](docs/WINDOWS-BUILD.md).

## Работа с Caspian

1. Откройте адрес панели в браузере.
2. Войдите с паролем панели.
3. Вставьте свой конфиг.
4. Если в конфиге несколько серверов, выберите сервер.
5. Нажмите переключатель.
6. Подключите каждое устройство к Wi-Fi Caspian. Используйте пароль или QR-код, который показывает панель.

Если соединение не устанавливается, прочитайте сообщение в панели. Затем прочитайте [руководство по устранению неполадок](https://github.com/Iman/caspian/wiki/Troubleshooting.ru).

## Способы подключения

Caspian поддерживает 18 способов подключения.

ПРИМЕЧАНИЕ: Методы из второй таблицы появились в v0.3.0.

### Методы в v0.2.14

| Метод | Что вставить | UDP |
|---|---|---|
| VLESS | `vless://` | Да |
| VMess | `vmess://` | Да |
| Trojan | `trojan://` | Да |
| Shadowsocks | `ss://` | Да |
| SOCKS | `socks://` | Да |
| Hysteria2 | `hysteria2://`, `hy2://` | Да |

### Новые методы

| Метод | Что вставить | UDP |
|---|---|---|
| WireGuard | файл `.conf`, `wireguard://` | Да |
| AmneziaWG | файл `.conf` | Да |
| TUIC v5 | `tuic://` | Да |
| AnyTLS | `anytls://` | Да |
| Mieru | `mierus://`, `mieru://` | Да |
| Juicity | `juicity://` | Да |
| Hysteria 1 | `hysteria://`, клиентский конфиг JSON | Да |
| ShadowsocksR | `ssr://` | Да |
| NaiveProxy | `naive+https://`, файл `config.json` от NaiveProxy | Нет |
| ShadowTLS | конфиг sing-box или Clash | Нет |
| Tor с мостами | Строки мостов, по одной в строке | Нет |
| DNS-туннель | Объект JSON, показанный в [руководстве по протоколам](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | Нет |

«Да» в столбце UDP означает, что метод может передавать UDP. Ваш сервер тоже должен это разрешать.

VLESS, VMess и Trojan могут использовать такие транспорты: raw (tcp), ws, grpc, httpupgrade, xhttp и mkcp. Некоторые сочетания метода, транспорта и защиты не работают. Полный список приведён в [руководстве по протоколам](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru).

## Форматы конфигов

Можно вставить такие форматы:

- Одну ссылку или список ссылок
- Содержимое подписки в Base64
- YAML для Clash и Clash.Meta
- Xray JSON: один конфиг или список конфигов
- sing-box JSON
- SIP008

Caspian берёт из конфига только серверы. Он не использует правила маршрутизации и настройки DNS.

Если Caspian не может использовать конфиг, панель показывает причину.

ВНИМАНИЕ: Не используйте ссылки `ss://`, которым нужен плагин. Caspian игнорирует параметр `plugin=` и не показывает сообщение.

Вы можете сохранить адрес подписки в панели. Когда вы нажимаете кнопку обновления (Refresh), Caspian получает новый список через туннель.

## Средства против DPI

Глубокая проверка пакетов (DPI) читает начало соединения. Сеть использует результат, чтобы блокировать соединение. В Caspian есть три необязательных средства:

| Средство | Функция |
|---|---|
| Ложное имя сервера (подмена SNI) | Отправляет TLS-приветствие с другим именем сервера перед настоящим соединением |
| Разделение TCP | Отправляет первое TLS-приветствие двумя частями |
| Разделение TLS-записи | Делит TLS-приветствие на две записи |

Эти средства можно использовать вместе или по отдельности. Они работают с VLESS, VMess и Trojan по IPv4 поверх TCP. Двум средствам разделения нужен обычный TLS. Они не работают с конфигурацией без шифрования. Эти средства не меняют проверку сертификатов.

Результат зависит от сети. Тесты на одном компьютере показывают, что данные остаются неизменными. Они не показывают, что эти средства проходят фильтр провайдера. Прочитайте [настройку SNI и ограничения (English)](docs/SNI.md).

## Ограничения

- Компьютер с Caspian должен оставаться включённым.
- Прокси-сервер используют только устройства в сети Wi-Fi Caspian.
- NaiveProxy, ShadowTLS, Tor и DNS-туннель не передают UDP. С этими методами Caspian блокирует UDP. Некоторые звонки и игры не работают.
- Tor не входит в состав программы. Вы должны установить его сами. Панель показывает шаги.
- Для Mieru на компьютере с Caspian нужно точное время.
- ShadowsocksR использует старое шифрование со слабой защитой. Его шифр `none` не шифрует данные.
- Клиент NaiveProxy в Caspian не использует код Chromium. Его легче распознать, чем оригинальный клиент.
- При запуске Caspian не проверяет сервер для методов, которые используют UDP для связи с сервером.
- Сеть может заблокировать любой из этих методов.
- В Windows при аварийном завершении службы Caspian точка доступа останавливается, и компьютер снова использует собственное подключение к интернету. Защита действует для подключённых устройств.

ВНИМАНИЕ: Не используйте конфиг без шифрования, если можете получить конфиг с TLS или REALITY. Без шифрования ваш интернет-провайдер может видеть адреса, которые вы посещаете. Он также может скопировать данные для входа из конфига. Для таких конфигов панель показывает предупреждение.

## Результаты тестов

| Тест | Методы | Результат |
|---|---|---|
| Настоящий телефон в настоящей точке доступа, выходной адрес записан | VLESS с REALITY, WebSocket, HTTPUpgrade и XHTTP | Пройден |
| Автоматический тест через локальный тестовый сервер | Все 18 методов | Пройден |
| Настоящий сервер в интернете, из Linux, туннельное устройство выключено, 23 декабря 2026: веб-трафик, и UDP там, где метод его передаёт | Все новые методы, кроме DNS-туннеля. Tor только с мостом obfs4 | Пройден |
| Настоящий телефон в точке доступа, Windows 11, 23 декабря 2026 | VLESS с REALITY, TUIC v5 | Пройден |
| Настоящий телефон в точке доступа, Raspberry Pi 5, интернет и точка доступа на встроенном Wi-Fi 2,4 ГГц, 23 декабря 2026 | VLESS с REALITY | Пройден |
| Настоящий телефон в настоящей точке доступа | Все остальные методы | Не проводился |

В автоматическом тесте вместо Tor используется программа-заменитель.

Не проверено: DNS-туннель на настоящем сервере; остальные новые методы через точку доступа; коммерческий провайдер; мосты webtunnel и meek_lite; скорость; Caspian на компьютере, где также работает Docker; точка доступа macOS с этой версией.

Подробности о каждом методе приведены в [руководстве по протоколам](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru). [README версии v0.2.14](https://github.com/Iman/caspian/blob/v0.2.14/README.ru.md) хранит полные записи тестов за август и сентябрь 2026 года.

Чтобы выполнить тесты, прочитайте [Разработку и тестирование](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru). Устройство программы и сетевые схемы описаны в разделе [Архитектура](https://github.com/Iman/caspian/wiki/Architecture.ru).

## Удаление

Эти шаги предназначены для Linux и Raspberry Pi. Для других систем прочитайте руководство по установке.

1. Выполните эту команду:

       sudo /usr/local/bin/caspian-uninstall

2. Когда программа удаления спросит о `/var/lib/caspian`, выберите, нужно ли сохранить сохранённый конфиг.

Программа удаления восстанавливает сетевые настройки и удаляет файлы Caspian. Она не удаляет `hostapd`, `dnsmasq` и другие пакеты.

| Параметр | Функция |
|---|---|
| `--dry-run` | Показывает каждое действие и ничего не меняет |
| `--purge -y` | Также стирает сохранённый конфиг и учётную запись `caspian`, без вопросов |
| `--force` | Удаляет программу, когда сетевые настройки нельзя восстановить |

Если вы используете `--force`, перезагрузите компьютер после завершения программы удаления.

Если программы удаления нет на компьютере, выполните эту команду:

    sudo /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Iman/caspian/main/uninstall.sh)"

## Руководства

<div dir="ltr" align="left">

| Тема | English | فارسی | Русский | 中文 | العربية | اردو | Türkçe |
|---|---|---|---|---|---|---|---|
| Начало работы | [English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) |
| Установка | [English](https://github.com/Iman/caspian/wiki/Installation) | [فارسی](https://github.com/Iman/caspian/wiki/Installation.fa) | [Русский](https://github.com/Iman/caspian/wiki/Installation.ru) | [中文](https://github.com/Iman/caspian/wiki/Installation.zh) | [العربية](https://github.com/Iman/caspian/wiki/Installation.ar) | [اردو](https://github.com/Iman/caspian/wiki/Installation.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Installation.tr) |
| Установка на Linux и Raspberry Pi | [English](https://github.com/Iman/caspian/wiki/Install-Linux) | [فارسی](https://github.com/Iman/caspian/wiki/Install-Linux.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-Linux.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-Linux.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-Linux.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-Linux.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-Linux.tr) |
| Установка на macOS | [English](https://github.com/Iman/caspian/wiki/Install-macOS) | [فارسی](https://github.com/Iman/caspian/wiki/Install-macOS.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-macOS.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-macOS.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-macOS.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-macOS.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-macOS.tr) |
| Установка на Windows | [English](https://github.com/Iman/caspian/wiki/Install-Windows) | [فارسی](https://github.com/Iman/caspian/wiki/Install-Windows.fa) | [Русский](https://github.com/Iman/caspian/wiki/Install-Windows.ru) | [中文](https://github.com/Iman/caspian/wiki/Install-Windows.zh) | [العربية](https://github.com/Iman/caspian/wiki/Install-Windows.ar) | [اردو](https://github.com/Iman/caspian/wiki/Install-Windows.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Install-Windows.tr) |
| Протоколы и транспорты | [English](https://github.com/Iman/caspian/wiki/Protocols-and-Transports) | [فارسی](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.fa) | [Русский](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru) | [中文](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.zh) | [العربية](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ar) | [اردو](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.tr) |
| Архитектура и потоки данных | [English](https://github.com/Iman/caspian/wiki/Architecture) | [فارسی](https://github.com/Iman/caspian/wiki/Architecture.fa) | [Русский](https://github.com/Iman/caspian/wiki/Architecture.ru) | [中文](https://github.com/Iman/caspian/wiki/Architecture.zh) | [العربية](https://github.com/Iman/caspian/wiki/Architecture.ar) | [اردو](https://github.com/Iman/caspian/wiki/Architecture.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Architecture.tr) |
| Панель и настройки | [English](https://github.com/Iman/caspian/wiki/Panel-and-Configuration) | [فارسی](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.fa) | [Русский](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ru) | [中文](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.zh) | [العربية](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ar) | [اردو](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.tr) |
| Безопасность и конфиденциальность | [English](https://github.com/Iman/caspian/wiki/Security-and-Privacy) | [فارسی](https://github.com/Iman/caspian/wiki/Security-and-Privacy.fa) | [Русский](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ru) | [中文](https://github.com/Iman/caspian/wiki/Security-and-Privacy.zh) | [العربية](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ar) | [اردو](https://github.com/Iman/caspian/wiki/Security-and-Privacy.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Security-and-Privacy.tr) |
| Разработка и тестирование | [English](https://github.com/Iman/caspian/wiki/Development-and-Testing) | [فارسی](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) | [Русский](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru) | [中文](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh) | [العربية](https://github.com/Iman/caspian/wiki/Development-and-Testing.ar) | [اردو](https://github.com/Iman/caspian/wiki/Development-and-Testing.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Development-and-Testing.tr) |
| Устранение неполадок и известные дефекты | [English](https://github.com/Iman/caspian/wiki/Troubleshooting) | [فارسی](https://github.com/Iman/caspian/wiki/Troubleshooting.fa) | [Русский](https://github.com/Iman/caspian/wiki/Troubleshooting.ru) | [中文](https://github.com/Iman/caspian/wiki/Troubleshooting.zh) | [العربية](https://github.com/Iman/caspian/wiki/Troubleshooting.ar) | [اردو](https://github.com/Iman/caspian/wiki/Troubleshooting.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Troubleshooting.tr) |
| Релизы и сопровождение | [English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) |
| Лицензия и используемые проекты | [English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr) |
| Карта документации | [English](https://github.com/Iman/caspian/wiki/Documentation-Map) | [فارسی](https://github.com/Iman/caspian/wiki/Documentation-Map.fa) | [Русский](https://github.com/Iman/caspian/wiki/Documentation-Map.ru) | [中文](https://github.com/Iman/caspian/wiki/Documentation-Map.zh) | [العربية](https://github.com/Iman/caspian/wiki/Documentation-Map.ar) | [اردو](https://github.com/Iman/caspian/wiki/Documentation-Map.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Documentation-Map.tr) |
| Переводы | [English](https://github.com/Iman/caspian/wiki/Translations) | [فارسی](https://github.com/Iman/caspian/wiki/Translations.fa) | [Русский](https://github.com/Iman/caspian/wiki/Translations.ru) | [中文](https://github.com/Iman/caspian/wiki/Translations.zh) | [العربية](https://github.com/Iman/caspian/wiki/Translations.ar) | [اردو](https://github.com/Iman/caspian/wiki/Translations.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Translations.tr) |
| Шаблон страницы | [English](https://github.com/Iman/caspian/wiki/Page-Template) | [فارسی](https://github.com/Iman/caspian/wiki/Page-Template.fa) | [Русский](https://github.com/Iman/caspian/wiki/Page-Template.ru) | [中文](https://github.com/Iman/caspian/wiki/Page-Template.zh) | [العربية](https://github.com/Iman/caspian/wiki/Page-Template.ar) | [اردو](https://github.com/Iman/caspian/wiki/Page-Template.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Page-Template.tr) |

</div>

## Сообщить о проблеме

Создайте [отчёт о проблеме](https://github.com/Iman/caspian/issues/new?template=bug_report.yml). Укажите название метода и сообщение об ошибке.

ВНИМАНИЕ: Не отправляйте свой конфиг, пароли или адрес сервера. Отчёт общедоступен.

## Лицензия

AGPL-3.0-or-later. [LICENSE](LICENSE) | [NOTICE](NOTICE) | [English](https://github.com/Iman/caspian/wiki/Licence-and-Credits) | [فارسی](https://github.com/Iman/caspian/wiki/Licence-and-Credits.fa) | [Русский](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ru) | [中文](https://github.com/Iman/caspian/wiki/Licence-and-Credits.zh) | [العربية](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ar) | [اردو](https://github.com/Iman/caspian/wiki/Licence-and-Credits.ur) | [Türkçe](https://github.com/Iman/caspian/wiki/Licence-and-Credits.tr)

<!-- SNI upstream credits -->

Благодарности за подмену SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0), а также WinDivert (LGPL-3.0) в Windows x64.

Благодарности за добавленные способы подключения:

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

[Сторонние лицензии, версии исходного кода и благодарности](docs/THIRD-PARTY.md).

## История звёзд

<a href="https://www.star-history.com/#iman/caspian&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=iman%2Fcaspian&type=date&theme=dark&legend=top-left">
    <img alt="График звёзд Caspian на GitHub" src="https://api.star-history.com/chart?repos=iman%2Fcaspian&type=date&legend=top-left">
  </picture>
</a>
