<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<a id="releases-and-maintenance"></a>
# Релизы и обслуживание



[Caspian вики](https://github.com/Iman/caspian/wiki/Home.ru)

Используйте руководство по установке для проверки загрузки, обновлений и доступных процедур удаления. Автоматизация упаковки и выпуска остается в репозитории.



Версия v0.3.0 добавляет двенадцать методов подключения: WireGuard, AmneziaWG, TUIC v5, AnyTLS, NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor с мостами и DNS-туннель. Она также читает sing-box JSON и SIP008.

Версия v0.2.14 ограничивает повторные попытки при конфликтах портов в тестах туннеля пятью попытками. Она добавляет регрессионные тесты и переводит основные действия CI на Node.js 24. Эти изменения входят в [запрос на слияние №12](https://github.com/Iman/caspian/pull/12).

Каждый тег версии запускает процесс подготовки релиза. Процесс выполняет обязательные проверки сборки, затем собирает двоичные файлы Linux и установщики Windows и macOS. Он сохраняет эти файлы и `SHA256SUMS` в артефакте Actions с именем `release-<tag>`.

Сопровождающий проекта скачивает артефакт и проверяет контрольные суммы и версию. Затем он через свою учетную запись GitHub загружает все файлы в черновик релиза и публикует его. После публикации GitHub блокирует изменения тега и файлов релиза.

Теги с суффиксом, например `v1.2.3-rc.1`, требуют предварительного релиза. Предварительный релиз не должен заменять последнюю стабильную версию.

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)



<!-- Caspian guide navigation -->

Путеводители по Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [Подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).


<!-- English-source-sha256: 086208cb00e1b83de9af7f1b5a74a77af2b90466de7d2d2fb65132f9b2343f29 -->
