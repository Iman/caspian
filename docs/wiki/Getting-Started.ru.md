<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Getting-Started) | [فارسی](https://github.com/Iman/caspian/wiki/Getting-Started.fa) | [Русский](https://github.com/Iman/caspian/wiki/Getting-Started.ru) | [中文](https://github.com/Iman/caspian/wiki/Getting-Started.zh) | [العربية](https://github.com/Iman/caspian/wiki/Getting-Started.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Getting-Started.tr) | [اردو](https://github.com/Iman/caspian/wiki/Getting-Started.ur)

</div>

<a id="getting-started"></a>
# Начало работы

[Схемы подключения, настройка с кабелем, перезапуск службы и частые ошибки описаны в руководстве по устранению неполадок для домашних пользователей.](https://github.com/Iman/caspian/wiki/Troubleshooting.ru)

[Вики Caspian](https://github.com/Iman/caspian/wiki/Home.ru)

> Это руководство взято из прежнего README. Даты измерений сохранены. Перенос документации не означает, что проведён новый тест.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="what-it-is-for"></a>
## Для чего нужен Caspian

Caspian предназначен для человека, который получил рабочий конфиг от того, кому доверяет, и хочет, чтобы устройства в комнате работали. Такой человек не станет открывать терминал, читать лог или редактировать файлы. После установки все действия выполняются в панели. См. [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md), разделы 5.1 и 5.2.

В качестве движка используется xray-core v26.11.9 (версия модуля Go `v1.260327.1-0.20261109052709-676eaf66f8f0`). Он встроен в исполняемый файл и не скачивается отдельно. Для разбора ссылок используется пакет `share` из XTLS/libXray под лицензией MIT. Его копия взята по тегу v26.3.27 и хранится в `third_party/libxray-share/` вместе с его лицензией.

Список `supportedSchemes` в [`internal/link/link.go`](https://github.com/Iman/caspian/blob/main/internal/link/link.go) принимает шестнадцать схем: `vless`, включая REALITY, а также `vmess`, `trojan`, `ss`, `socks`, `hysteria2`, `hy2`, `naive+https`, `mierus`, `mieru`, `juicity`, `hysteria`, `ssr`, `tuic`, `anytls` и `wireguard`. Всё остальное, включая `snell`, отклоняется с указанием названия. Файлы `.conf` для WireGuard и AmneziaWG, JSON для sing-box и SIP008 вставляются в то же поле.

Новые методы и форматы появились в v0.3.0.

Можно вставить и запустить ещё восемь методов: NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor с мостами и DNS-туннель. Новые методы, кроме DNS-туннеля, прошли тест с настоящим сервером 23 декабря 2026 года. Большинство из них не проверено через точку доступа. См. [Результаты тестов](https://github.com/Iman/caspian/wiki/Protocols-and-Transports.ru#test-status). Tor вы должны установить сами: Caspian не содержит его и не скачивает. ShadowTLS, NaiveProxy, DNS-туннель и Tor не передают UDP. Для Mieru нужны правильные часы. ShadowsocksR не даёт современной защиты, а его шифр `none` ничего не шифрует. NaiveProxy здесь не использует Chromium, и его легче распознать. `juicity-server` обрезает пакеты UDP до 2048 байт.

Конфиг без шифрования тоже работает: VLESS к публичному серверу без TLS, REALITY или VLESS Encryption, SOCKS к публичному серверу и ShadowsocksR с шифром `none`. Панель предупреждает, что интернет-провайдер может видеть имена и адреса посещаемых сайтов, может скопировать данные для входа из конфига и читать любую страницу, открытую не по HTTPS. Попросите конфиг с TLS или REALITY. Ложное имя SNI и разделение TLS для такого конфига не разрешаются.

<a id="what-it-needs"></a>
## Что нужно для работы

Для подключения нужна Windows 10 версии 2004 (сборка 19041) или новее. На более старой Windows, начиная с версии 1607, Caspian устанавливается, панель открывается и сообщает, что эта версия не может делать. Текущие релизы поддерживают Windows 10 версии 2004 (сборка 19041) или новее и Windows 11 на x64 и ARM64, macOS 13 или новее на Intel и Apple Silicon, а также Linux на x86_64, ARM64, ARMv7 и ARMv6. Android и iOS не могут служить устройством с Caspian: телефоны и планшеты подключаются к Wi-Fi Caspian как обычные клиенты.

В файле [`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md) записано, на каком компьютере разрабатывалась и измерялась программа: Raspberry Pi 5 Model B Rev 1.0, Debian 13 (trixie), ядро 6.18.34+rpt-rpi-2712 aarch64, nftables 1.1.3, iw 6.9, iproute2 6.15.0, brcmfmac на phy0, NetworkManager, настроенный через netplan.

Скрипт [`install.sh`](https://github.com/Iman/caspian/blob/main/install.sh) отказывается работать ещё до любых изменений на компьютере, если это не Linux на x86_64, aarch64, armv7l или armv6l с systemd 240 или новее и с правами root. В каждом отказе названо, что именно найдено.

В Linux и Raspberry Pi можно использовать одну из схем ниже или один встроенный радиомодуль и для интернета, и для точки доступа. См. [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md), раздел 4.7. Текущая версия для macOS получает интернет по кабелю Ethernet и создаёт точку доступа на встроенном Wi-Fi. В Windows нужен адаптер Wi-Fi с поддержкой Mobile Hotspot (мобильной точки доступа).

```mermaid
flowchart LR
    subgraph modea["Mode A, measured"]
        A1["Ethernet<br/>brings the internet in"] --- A2["Built-in WiFi<br/>becomes the hotspot"]
    end
    subgraph modeb["Mode B, never run on real hardware"]
        B1["Built-in WiFi<br/>brings the internet in"] --- B2["USB adapter reporting AP support<br/>becomes the hotspot"]
    end
```

Режим B (интернет по встроенному Wi-Fi, точка доступа на USB-адаптере) ни разу не запускался. В `PROVENANCE.md` записано, что на тестовом компьютере ровно один радиомодуль и нет ни одного USB-устройства. Поэтому все тестовые данные для режима B в репозитории написаны вручную, а не сняты с реальной системы.

Один радиомодуль для обеих задач работает, только если это позволяют сам модуль и его драйвер. 23 декабря 2026 года Raspberry Pi 5 использовал один встроенный радиомодуль на одном канале и для интернета, и для точки доступа, и телефон работал через эту точку доступа.

**При измерении 30 августа 2026 года запуск точки доступа лишил устройство с Caspian собственного подключения по Wi-Fi.** Драйвер `brcmfmac` отклоняет команду `iw phy phy0 interface add ap0 type __ap` с ошибкой `Input/output error (-5)`, хотя `iw list` сообщает, что такое сочетание поддерживается. Поэтому программа переходит к запасному варианту и занимает `wlan0`: забирает интерфейс у NetworkManager, удаляет его адрес в домашней сети и меняет тип интерфейса. И отказ, и успешный захват интерфейса измерены и записаны в `PROVENANCE.md`. Панель и лог сообщают, чем это обернётся, ещё до того, как это произойдёт. Тест: `TestTheTakeoverSaysWhatItCost`. Результат 23 декабря 2026 года отличается от этого. Причина не установлена.

Создание второго интерфейса остаётся первым вариантом, потому что, когда оно работает, пользователь ничего не теряет. К запасному варианту программа переходит, только если первый вариант был опробован и отклонён. Перед этим первый план полностью отменяется.

<!-- SNI upstream credits -->

Благодарности за подмену SNI: [patterniha/SNI-Spoofing](https://github.com/patterniha/SNI-Spoofing) (GPL-3.0), а также WinDivert (LGPL-3.0) в Windows x64.
[Сторонние лицензии, версии исходного кода и благодарности](https://github.com/Iman/caspian/blob/main/docs/THIRD-PARTY.md).

<!-- Caspian guide navigation -->

Руководства Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).

<!-- English-source-sha256: bfaada8371e7415d0a69c962e94adadd9f0564bafe265491a8619ac509f909db -->
