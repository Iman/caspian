<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Development-and-Testing) | [فارسی](https://github.com/Iman/caspian/wiki/Development-and-Testing.fa) | [Русский](https://github.com/Iman/caspian/wiki/Development-and-Testing.ru) | [中文](https://github.com/Iman/caspian/wiki/Development-and-Testing.zh) | [العربية](https://github.com/Iman/caspian/wiki/Development-and-Testing.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Development-and-Testing.tr) | [اردو](https://github.com/Iman/caspian/wiki/Development-and-Testing.ur)

</div>

<a id="development-and-testing"></a>
# Разработка и тестирование



[Caspian вики](https://github.com/Iman/caspian/wiki/Home.ru)

> Это руководство взято из существующего README. Его измерения сохраняют свои первоначальные даты; этот шаг документации не сообщает о новом тестовом запуске.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="running-it"></a>
## Запускаем это

Соберите двоичный файл и передайте его установщику. Этот путь не нуждается в освобождении, и
установщик воспринимает его как для реальной установки, так и для пробного прогона:

```
go build -o /tmp/caspian-linux-arm64 ./cmd/caspian
sha256sum /tmp/caspian-linux-arm64 | sed 's|/tmp/||' > /tmp/SHA256SUMS

env CASPIAN_LOCAL_BINARY=/tmp/caspian-linux-arm64 \
    CASPIAN_LOCAL_CHECKSUMS=/tmp/SHA256SUMS \
    bash install.sh --dry-run --yes
```

Загрузите `--dry-run`, чтобы установить по-настоящему. Без `CASPIAN_LOCAL_CHECKSUMS`
Таким образом, установщик предупреждает, что он устанавливает непроверенный двоичный файл.
[`docs/INSTALL.md`](https://github.com/Iman/caspian/blob/main/docs/INSTALL.md) — это полный модуль Runbook. В комплект входит поддельный ремень безопасности `uname` для
хождение отказов на машине, на которую невозможно установить.

Бинарный файл имеет четыре подкоманды:

```
caspian serve --privileged     root: routes, firewall, access point, engine
caspian serve --panel          the caspian user: the web panel, nothing privileged
caspian check                  report what this box looks like; changes nothing
caspian version
```

Намеренно отсутствует подкоманда, которая применяет конфигурацию или управляет коммутатором.
CLI сам об этом говорит: «После запуска установщика все, что делает человек,
происходит на панели».

[`uninstall.sh`](https://github.com/Iman/caspian/blob/main/uninstall.sh) удаляет модули, двоичный файл и каталоги и воспроизводит
сетевой журнал, чтобы ящик оставался в том виде, в котором он был найден. Прочтите [дефект D5](https://github.com/Iman/caspian/wiki/Troubleshooting.ru), прежде чем полагаться на него.

Если другой процесс занимает порт теста туннеля, слушатель повторяет запуск на новом порте петлевого интерфейса. Запуск допускает не более пяти попыток. При других ошибках запуска тест сразу завершается ошибкой. [Регрессионные тесты](https://github.com/Iman/caspian/blob/main/test/tunnel/ports_test.go) охватывают конфликты портов клиента и сервера, трафик после восстановления, предел попыток, другие ошибки и распознавание ошибки привязки порта в Windows.

Запустите тесты командой `go test -count=1 -race ./test/tunnel`.

<a id="the-rules-this-project-holds-itself-to"></a>
## Правила, которых придерживается этот проект

Это не стремления. У каждого есть механизм, и механизм имеет имя.

**Ничто не называется работой без выходного IP-адреса, полученного из реального трафика.**
[`docs/2026-08-29-design.md`](https://github.com/Iman/caspian/blob/main/docs/2026-08-29-design.md), раздел 6. Соединение не является результатом. Аппаратное обеспечение
Оценки жгута НЕПОДТВЕРЖДЕНО, не ПРОЙДЕНО, когда IP-адрес выхода не был захвачен и выход 1.

**Уверенно неверное предложение хуже, чем отсутствие предложения.** Читатель, которому говорят
что-то обрабатывается правильно, приходит к выводу, что проверять нечего. Итак,
исправление оставляет после себя испытание, а не лучший приговор.
`TestNothingInTheApplianceWatchesTheUplink` существует, потому что два документа однажды
утверждал, что приставка следит за восходящей линией связи и перезагружает брандмауэр при движении.

**Запущенный процесс не является свидетельством его работы.** Интерфейс точки доступа
считывать данные из ядра до того, как к нему что-либо привяжется, и точка доступа будет
прочитайте еще раз, прежде чем служба сообщит о своем запуске. Оба ридбека были добавлены
после одного измеренного события, в котором каждая команда добилась успеха.

**Каждый сценарий провалился.** `TestEveryScenarioCanFail` вводит
именованный дефект в каждом поведении и требует, чтобы он стал красным. Тест, которого ни у кого нет
Видимый сбой - это зеленый свет, ни к чему не подключенный.

**Происхождение прибора указано в его имени файла.** `capture-pi5-` — байт.
вывод реальной команды на цель, `scenario-` - машина, которой ни у кого нет
измерено, а `golden-` — результат собственного проекта. Тест на чтение
Файл `capture-pi5-` заявляет о цели. Тест чтения `scenario-`
файл нет.

**Учетные данные в коммите являются постоянными.** `test/goldenscan` проверяет каждый
фиксированное приспособление для зарегистрированных дозорных и для форм учетных данных, и это
проверяет имена файлов, а также тела файлов. Было замечено, как ловят подброшенную
секрет каждого класса, который он знает.

**Минимальный уровень покрытия — это храповик.** Каждое число в [`scripts/gate.sh`](https://github.com/Iman/caspian/blob/main/scripts/gate.sh) — это то, что
пакет, измеренный после работы, которая его представила, а не для кого-то
надеялся. Пакет без строки не является закрытым, а отсутствие строки означает
«Этаж еще не согласован», а не «Этот пакет охвачен».

**Привилегированная сторона не доверяет ничему, что отправляет вызывающая сторона.** Каждое поле каждого
запрос сверяется с тем, что эта машина обнаружила для себя. Отказ – это
код неисправности из закрытого набора, никогда не является предложением и никогда не является значением, которое вызывает вызывающая сторона.
отправил.

**Прибор не запрашивает у Интернета ничего, о чем вы его не просили.** Никакой телеметрии, никакого домашнего телефона, никаких сбоев.
загрузки, без веб-шрифта, без файла геоданных и без преобразователя Google по умолчанию.



[Architecture](https://github.com/Iman/caspian/wiki/Architecture.ru) | [Panel-and-Configuration](https://github.com/Iman/caspian/wiki/Panel-and-Configuration.ru) | [Troubleshooting](https://github.com/Iman/caspian/wiki/Troubleshooting.ru)

<!-- Caspian guide navigation -->

Путеводители по Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [Подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).


<!-- English-source-sha256: d62d998eec33b27840ada6481069b381c06ac5bc739a8302523d58278f5885c9 -->
