<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

<a id="releases-and-maintenance"></a>
# Релизы и сопровождение

[Вики Caspian](https://github.com/Iman/caspian/wiki/Home.ru)

Как проверить скачанный файл, обновить или удалить программу, описано в руководстве по установке. Упаковка и автоматизация выпуска остаются в репозитории.

В версии v0.3.0 добавлены двенадцать способов подключения: WireGuard, AmneziaWG, TUIC v5, AnyTLS, NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor с мостами и DNS-туннель. Она также читает JSON для sing-box и SIP008.

В версии v0.2.14 число повторных попыток при занятом порте туннельного теста ограничено пятью. В ней добавлены регрессионные тесты, а основные действия CI переведены на Node.js 24. Эти изменения входят в [pull request #12](https://github.com/Iman/caspian/pull/12).

Каждый тег версии запускает процесс выпуска релиза. Этот процесс выполняет проверки сборки, затем собирает исполняемые файлы для Linux и установщики для Windows и macOS. Эти файлы и `SHA256SUMS` он сохраняет в артефакте Actions с именем `release-<tag>`.

Сопровождающий проекта скачивает артефакт и проверяет его контрольные суммы и версию. Затем он под своей учётной записью GitHub загружает все файлы в черновик релиза и публикует его. После публикации GitHub блокирует тег и файлы релиза.

Тегам с суффиксом, например `v1.2.3-rc.1`, нужен предварительный релиз (prerelease). Предварительный релиз не должен заменять последний стабильный релиз.

- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)

<!-- Caspian guide navigation -->

Руководства Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).

<!-- English-source-sha256: 086208cb00e1b83de9af7f1b5a74a77af2b90466de7d2d2fb65132f9b2343f29 -->
