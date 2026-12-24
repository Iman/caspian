<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Development-and-Testing) | [فارسی](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) | [Русский](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru) | [中文](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh) | [العربية](https://github.com/Iman/caspian/wiki/Development-and-Testing.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Development-and-Testing.tr) | [اردو](https://github.com/Iman/caspian/wiki/Development-and-Testing.ur)

</div>

<a id="development-and-testing"></a>
# Разработка и тестирование

[Вики Caspian](https://github.com/Iman/caspian/wiki/Home.ru)

> Это руководство взято из прежнего README. Даты измерений сохранены. Перенос документации не означает, что проведён новый тест.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="running-it"></a>
## Запуск

Соберите исполняемый файл и передайте его установщику. Этому способу не нужен релиз, и установщик принимает такой файл как для настоящей установки, так и для пробного прогона:

    go build -o /tmp/caspian-linux-arm64 ./cmd/caspian
    sha256sum /tmp/caspian-linux-arm64 | sed 's|/tmp/||' > /tmp/SHA256SUMS

    env CASPIAN_LOCAL_BINARY=/tmp/caspian-linux-arm64 \
        CASPIAN_LOCAL_CHECKSUMS=/tmp/SHA256SUMS \
        bash install.sh --dry-run --yes

Чтобы установить по-настоящему, уберите `--dry-run`. Без `CASPIAN_LOCAL_CHECKSUMS` установщик прямо предупреждает, что устанавливает непроверенный исполняемый файл. Полная пошаговая инструкция - [`docs/INSTALL.md`](https://github.com/Iman/caspian/blob/main/docs/INSTALL.md). В ней есть вспомогательная подмена `uname`, чтобы пройти по всем отказам на компьютере, куда установить нельзя.

У исполняемого файла четыре подкоманды:

    caspian serve --privileged     root: routes, firewall, access point, engine
    caspian serve --panel          the caspian user: the web panel, nothing privileged
    caspian check                  report what this box looks like; changes nothing
    caspian version

Подкоманды, которая применяет конфиг или нажимает переключатель, намеренно нет. Об этом говорит и сама программа в командной строке: «After the installer has run, everything a person does happens in the panel.» (После работы установщика всё, что делает человек, происходит в панели.)

[`uninstall.sh`](https://github.com/Iman/caspian/blob/main/uninstall.sh) удаляет службы systemd, исполняемый файл и папки и выполняет обратные действия из журнала изменений сети, чтобы компьютер остался таким, каким был. Прежде чем на это полагаться, прочитайте [дефект D5](https://github.com/Iman/caspian/wiki/Troubleshooting.ru).

Если порт для туннельного теста занял другой процесс, приёмник повторяет попытку на новом порту loopback. При запуске допускается не более пяти попыток. Остальные ошибки запуска приводят к немедленному отказу. [Регрессионные тесты](https://github.com/Iman/caspian/blob/main/test/tunnel/ports_test.go) охватывают занятые порты клиента и сервера, трафик после восстановления, ограничение числа повторов, другие ошибки и распознавание ошибок привязки порта в Windows.

Тесты запускаются командой `go test -count=1 -race ./test/tunnel`.

<a id="the-rules-this-project-holds-itself-to"></a>
## Правила, которых придерживается проект

Это не пожелания. У каждого правила есть механизм, и он назван.

**Ничто не называется работающим без выходного IP, записанного с настоящего трафика.** [`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md), раздел 6. Подключение - это ещё не результат. Если выходной IP не записан, стенд на оборудовании ставит оценку UNPROVEN (не доказано), а не PASS (пройдено), и завершается с кодом 1.

**Уверенная неверная фраза хуже, чем никакой.** Читатель, которому сказали, что что-то обработано правильно, делает вывод, что проверять нечего. Поэтому после исправления остаётся тест, а не более удачная фраза. `TestNothingInTheApplianceWatchesTheUplink` появился потому, что в двух документах когда-то утверждалось, будто устройство с Caspian следит за интернет-интерфейсом и перезагружает брандмауэр, когда тот меняется.

**Запущенный процесс не доказывает, что всё получилось.** Интерфейс точки доступа читается обратно из ядра до того, как к нему что-то привяжется, а точка доступа читается обратно до того, как служба сообщит, что работает. Обе проверки добавлены после одного измеренного случая, когда все команды вернули успех.

**Каждый сценарий видели проваливающимся.** `TestEveryScenarioCanFail` вносит в каждое поведение названный дефект и требует, чтобы тест стал красным. Тест, который никто не видел проваленным, - это зелёная лампочка, ни к чему не подключённая.

**Происхождение тестовых данных видно по имени файла.** `capture-pi5-` - это байты вывода настоящей команды на целевом компьютере, `scenario-` - компьютер, которого никто не измерял, а `golden-` - собственный вывод проекта. Тест, читающий файл `capture-pi5-`, делает утверждение о целевом компьютере. Тест, читающий файл `scenario-`, - нет.

**Секрет в коммите остаётся навсегда.** `test/goldenscan` просматривает все сохранённые в репозитории тестовые данные на заранее зарегистрированные метки и на строки, похожие на секреты, и проверяет не только содержимое файлов, но и их имена. Видели, как он находит подброшенный секрет каждого известного ему вида.

**Пороги покрытия только повышаются.** Каждое число в [`scripts/gate.sh`](https://github.com/Iman/caspian/blob/main/scripts/gate.sh) - это то, что пакет показал после работы, в которой порог был введён, а не желаемая цель. Пакет без строки не проверяется, и отсутствие строки значит «порог пока не согласован», а не «этот пакет покрыт».

**Привилегированная сторона не доверяет ничему, что присылает вызывающий.** Каждое поле каждого запроса сверяется с тем, что этот компьютер определил сам. Отказ - это код ошибки из закрытого набора, а не предложение и не значение, присланное вызывающим.

**Устройство с Caspian не запрашивает из интернета ничего, о чём вы не просили.** Нет телеметрии, связи с разработчиком, отправки отчётов о сбоях, веб-шрифтов, файлов с геоданными и ни одного резолвера Google в значениях по умолчанию.

[Архитектура](https://github.com/Iman/caspian/wiki/Architecture.ru) | [Панель и настройки](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ru) | [Устранение неполадок](https://github.com/Iman/caspian/wiki/Troubleshooting.ru)

<!-- Caspian guide navigation -->

Руководства Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).

<!-- English-source-sha256: d62d998eec33b27840ada6481069b381c06ac5bc739a8302523d58278f5885c9 -->
