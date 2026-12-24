<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Architecture) | [فارسی](https://github.com/Iman/caspian/wiki/Architecture.fa) | [Русский](https://github.com/Iman/caspian/wiki/Architecture.ru) | [中文](https://github.com/Iman/caspian/wiki/Architecture.zh) | [العربية](https://github.com/Iman/caspian/wiki/Architecture.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Architecture.tr) | [اردو](https://github.com/Iman/caspian/wiki/Architecture.ur)

</div>

<a id="architecture-and-data-flow"></a>
# Архитектура и потоки данных

[Вики Caspian](https://github.com/Iman/caspian/wiki/Home.ru)

> Это руководство взято из прежнего README. Даты измерений сохранены. Перенос документации не означает, что проведён новый тест.
> [English](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.md) | [فارسی](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.fa.md) | [Русский](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.ru.md) | [中文](https://github.com/Iman/caspian/blob/108567a6a529be05b577ee68b65b48790f07e43d/README.zh.md)

<a id="architecture"></a>
## Архитектура

<a id="two-processes-one-binary"></a>
### Два процесса, один исполняемый файл

Один исполняемый файл работает в двух ролях, выбираемых подкомандой. Разделение нужно, чтобы ошибка в той части, которая разбирает ввод пользователя и обслуживает HTTP, не становилась ошибкой в той части, у которой есть права root. Это закреплено в [`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md), раздел «Two processes, one binary».

```mermaid
flowchart LR
    subgraph device["A device joined to the hotspot"]
        BR["Browser<br/>port 8088 on the hotspot address"]
    end

    subgraph panelproc["caspian serve --panel, runs as the caspian account"]
        PANEL["internal/panel<br/>routes, sessions, wording, rendering"]
        STATE["internal/state<br/>the only writer of state.json"]
        LINK1["internal/link<br/>parse the pasted share link"]
        ENG1["internal/engine<br/>Validate only, opens no socket"]
    end

    subgraph privproc["caspian serve --privileged, runs as root"]
        SVC["internal/privsvc<br/>Service.Start, Stop, Cut, Restore, Recover"]
        XCFG["internal/xcfg<br/>compose the engine document"]
        NETCFG["internal/netcfg<br/>routes, nftables, the teardown journal"]
        HOT["internal/hotspot<br/>hostapd and dnsmasq"]
        ENG2["internal/engine<br/>xray-core, in this process"]
    end

    BR --> PANEL
    PANEL --> STATE
    PANEL --> LINK1
    PANEL --> ENG1
    PANEL -->|"/run/caspian/priv.sock<br/>0660 root:caspian"| SVC
    SVC --> XCFG
    SVC --> NETCFG
    SVC --> HOT
    SVC --> ENG2
```

[`cmd/caspian/main.go`](https://github.com/Iman/caspian/blob/main/cmd/caspian/main.go) называет обе роли в собственной справке:

    caspian serve --privileged     root: routes, firewall, access point, engine
    caspian serve --panel          the caspian user: the web panel, nothing privileged

<a id="the-socket-and-why-the-vocabulary-is-closed"></a>
### Сокет и почему список команд закрыт

[`internal/panel/priv.go`](https://github.com/Iman/caspian/blob/main/internal/panel/priv.go) формулирует правило, ради которого и существует всё разделение: «A privileged helper that takes a path and an argument list from its client is not a boundary; it is a way to run anything as root.» (Привилегированный помощник, который принимает от клиента путь и список аргументов, не является границей: это способ запустить что угодно от имени root.) Точка с запятой принадлежит авторам. Предложение приведено дословно, потому что пересказ правила - это не правило.

Поэтому панель не может выразить «запусти это». Она может только назвать одно из восьми действий, а что означает каждое, решает привилегированная сторона. Этот закрытый набор - `panel.Actions`, и тест `TestActionVocabularyMatchesTheInterface` не проходит, если в интерфейс добавить метод без названия в списке.

| Действие | Что делает привилегированная сторона | Меняет компьютер |
|---|---|---|
| `detect` | Сообщает интерфейсы, возможности радиомодуля и выбранную подсеть | нет |
| `status` | Сообщает фазу движка, состояние точки доступа и отключён ли трафик | нет |
| `start` | Поднимает туннель и точку доступа | да |
| `stop` | Отключает их и выполняет обратные действия из журнала изменений | да |
| `recover` | Останавливает, выполняет обратные действия из журнала изменений и снова запускает по тому же запросу | да |
| `engine-log` | Возвращает последние строки лога движка, уже с вымаранными секретами | нет |
| `cut` | Отбрасывает пересылаемый трафик клиентов и оставляет всё остальное работать | да |
| `restore` | Возвращает пересылаемый трафик клиентов | да |

Один запрос, один ответ, одно соединение. Сообщение - это длина из 4 байт (big-endian), за которой идёт столько же байт JSON. Длина сверяется с `maxFrameBytes` до выделения памяти и разбора, поэтому слишком большое сообщение стоит четыре байта и один отказ. Неизвестные поля JSON отклоняются, а не игнорируются. `protocolVersion` проверяется в каждом запросе. Поэтому панель одного релиза, обращающаяся к привилегированной службе другого, получает названный отказ, а не поле, молча прочитанное как нулевое значение.

Обратно при ошибке передаётся только одно слово: `panel.Fault` из закрытого набора или `privsvc.Refusal` из второго закрытого набора. Собственный текст ошибки движка содержит ключи пользователя, поэтому он записывается в лог на привилегированной стороне и отбрасывается. В ответе нет поля, в котором он мог бы пройти.

<a id="who-owns-which-package"></a>
### Какой пакет за что отвечает

```mermaid
flowchart TB
    LINK["internal/link<br/>share link in, one outbound out.<br/>Carries no credential in an exported field"]
    XCFG["internal/xcfg<br/>everything around the outbound:<br/>TUN inbound, SOCKS, local DNS, routing"]
    ENGINE["internal/engine<br/>starts and stops xray-core.<br/>Redacts every line on the way in"]
    NETCFG["internal/netcfg<br/>plans the machine, generates the ruleset,<br/>journals the inverse of every change"]
    HOTSPOT["internal/hotspot<br/>renders and supervises hostapd and dnsmasq.<br/>Detects no interface, queries no radio"]
    STATE["internal/state<br/>state.json, atomically, 0600"]
    PANEL["internal/panel<br/>the web interface and the fault vocabulary"]
    PRIVSVC["internal/privsvc<br/>the order of the steps, and the readbacks"]

    PANEL --> LINK
    PANEL --> STATE
    PRIVSVC --> LINK
    PRIVSVC --> XCFG
    PRIVSVC --> NETCFG
    PRIVSVC --> HOTSPOT
    PRIVSVC --> ENGINE
    LINK --> XCFG
    XCFG --> ENGINE
```

`internal/privsvc` заново разбирает `StartRequest.ConfigJSON` с помощью `internal/link`, а не доверяет тому, что это сделала панель. Он также сверяет интернет-интерфейс с маршрутом по умолчанию самого этого компьютера, интерфейс точки доступа - с выводом `iw list` этого компьютера, а канал - с тем, что радиомодуль сообщил как пригодное.

<a id="where-state-lives-and-who-writes-it"></a>
### Где хранится состояние и кто его записывает

Два писателя, два файла, общих файлов нет. Ни один процесс не пишет в чужой файл, поэтому не нужны блокировки и нечему потерять обновление. [`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md), раздел «Who writes what», описывает это решение и более ранний вариант, который оно отменило.

```mermaid
flowchart TB
    subgraph panelowns["Written only by caspian serve --panel"]
        SJ["/var/lib/caspian/state.json<br/>0600 caspian. Holds the pasted config<br/>and the hotspot passphrase"]
    end

    subgraph privowns["Written only by caspian serve --privileged"]
        JN["/var/lib/caspian-service/netcfg.journal<br/>0600 root. The inverse of every change,<br/>written before the change"]
        HC["/run/caspian/hostapd.conf<br/>0600 root, tmpfs, rewritten every start"]
        DC["/run/caspian/dnsmasq.conf<br/>0600 root, tmpfs, rewritten every start"]
    end

    subgraph nofile["Held in memory and written to no file"]
        CUT["the cut"]
        EVT["the panel's event list"]
        RING["the engine log ring"]
    end
```

Привилегированная сторона вообще не читает файл состояния. Всё, что ей нужно, приходит в запросе на запуск. `TestPrivsvcReadsNoStateFile` просматривает исходный код самого пакета и не проходит, если тот когда-либо читает такой файл, чего комментарий не обеспечил бы.

Полная таблица путей, прав доступа и владельцев находится в [`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md). Там же закреплены порты: 53 для DNS клиентов в точке доступа, 5354 на loopback для DNS-приёмника движка, 8088 для панели, 10808 на loopback для диагностического входа SOCKS.

<a id="how-data-flows"></a>
## Как движутся данные

<a id="a-pasted-share-link-becomes-a-running-tunnel"></a>
### Вставленная ссылка превращается в работающий туннель

`startNow` в [`internal/panel/handlers.go`](https://github.com/Iman/caspian/blob/main/internal/panel/handlers.go) описывает порядок, и именно порядок различает три вида ошибок с конфигом. Пока не пройдены состояния 1 и 2 (State 1 и State 2 на схеме), на компьютере ничего не меняется.

```mermaid
sequenceDiagram
    autonumber
    participant U as The person at the panel
    participant PA as internal/panel
    participant LK as internal/link
    participant EN as internal/engine
    participant PS as internal/privsvc, root
    participant NC as internal/netcfg
    participant HS as internal/hotspot

    U->>PA: POST /power, on=1
    PA->>LK: link.Parse of the stored text
    Note over LK: State 1. It did not parse.<br/>The user has to fix the text.
    LK-->>PA: a Link that holds no credential in any exported field
    PA->>LK: Link.XrayConfig
    LK-->>PA: one outbound, tagged proxy, nulls removed
    PA->>EN: engine.Validate
    Note over EN: State 2. Read, and unusable as written.<br/>No socket opens. Nothing is dialled.
    PA->>PS: StartRequest over priv.sock
    PS->>PS: clock floor, re-parse, validate against this machine
    PS->>NC: Detect, then PlanNetwork
    PS->>PS: xcfg.Build, then engine.Validate again
    PS->>NC: Apply PreEngineSteps. The firewall is first.
    PS->>NC: AssertHotspotInterfaceReleased
    PS->>EN: Engine.Start. The tunnel device appears here.
    PS->>NC: Apply PostEngineSteps. Each needs the tunnel or engine listener.
    PS->>HS: Supervisor.Start: hostapd, then dnsmasq
    PS->>NC: AssertHotspotIsAccessPoint
    PS->>PS: probe the server
    Note over PS: State 3. The link was fine and the<br/>server did not answer. No rollback:<br/>the box is fully configured and blocking.
    PS-->>PA: nil, or one panel.Fault
```

Три детали этой последовательности несут всю конструкцию.

Документ движка составляется дважды по разным причинам. `internal/link` создаёт исходящий блок и больше ничего. `internal/xcfg` создаёт всё вокруг него: вход TUN, на который приходит трафик клиентов, локальный (loopback) вход SOCKS для диагностики и временного системного прокси macOS, локальный DNS-приёмник, политику резолверов и правила маршрутизации. Ничего из этого не берётся из того, что прислал вызывающий.

Запуск, не удавшийся на середине, отменяется полностью. В журнале изменений уже есть обратное действие для каждого изменения, записанное на диск до того, как изменение дошло до ядра. Неудачный запуск оставляет компьютер таким, каким он был.

Сервер, который не отвечает, - это не «наполовину настроенное» устройство. Все изменения удались, брандмауэр действует, и пересылаемый трафик клиентов заблокирован, потому что туннель ничего не передаёт. Поэтому об ошибке сообщается, и ничего не разбирается.

<a id="the-network-path-of-a-client-packet"></a>
### Сетевой путь пакета клиента

```mermaid
flowchart TB
    DEV["A joined device<br/>address from dnsmasq"] --> IF["The hotspot interface"]
    IF --> PRE["nft chain prerouting, type nat<br/>DNS on port 53 is redirected here"]
    PRE --> ROUTE{"Routing decision<br/>ip rule from the hotspot subnet<br/>lookup table 8410"}
    ROUTE -->|"tunnel route present"| TOTUN["oif is the tunnel device<br/>default route in table 8410"]
    ROUTE -->|"tunnel route withdrawn"| TOUP["oif is the uplink"]
    TOTUN --> FW1["nft chain forward, policy drop"]
    TOUP --> FW2["nft chain forward, policy drop"]
    FW1 -->|"iifname hotspot oifname tunnel<br/>ip saddr the hotspot subnet, accept"| POST["nft chain postrouting<br/>deliberately empty, no masquerade"]
    FW2 -->|"iifname hotspot oifname uplink, drop<br/>the leak block, first rule in the chain"| DROP["dropped"]
    POST --> TUN["The tunnel device<br/>a userspace netstack in the engine"]
    TUN --> OB["the outbound tagged proxy"]
    OB --> UP["The uplink<br/>a pinned host route to the server"]
    UP --> SRV["Your server"]
```

В блокировке утечки названы только точка доступа и интернет-интерфейс. Она не может перестать работать, когда исчезает туннель, потому что туннель в ней не упоминается. Каждое правило, разрешающее трафик клиентов, туннель называет, поэтому эти правила перестают совпадать, и политика отбрасывает всё.

Все интерфейсы сопоставляются по имени, а не по номеру. Номер определяется при загрузке набора правил, поэтому набор, называющий туннель по номеру, не загрузился бы, пока туннель не работает, то есть именно тогда, когда он должен действовать.

Цепочка postrouting пуста намеренно. Маскарадинг в сторону интернет-интерфейса - это та самая одна строка, которая незаметно превратила бы устройство с Caspian в обычный роутер.

<a id="what-the-tunnel-disappearing-does-to-that-path"></a>
### Что происходит с этим путём, когда туннель исчезает

```mermaid
flowchart TB
    GONE["The tunnel stops carrying traffic"] --> Q{"Does the device still exist?"}
    Q -->|"device removed"| WD["The kernel withdraws every route through it"]
    WD --> FB["Client traffic falls back to the main table<br/>and heads for the uplink"]
    FB --> LB["The leak block matches: iifname hotspot oifname uplink, drop"]
    Q -->|"device persists with nothing servicing it"| ENTER["Traffic enters the tunnel device"]
    ENTER --> NOWHERE["Nothing reads it. It goes no further."]
    LB --> SAFE["No client traffic leaves"]
    NOWHERE --> SAFE
```

Какая ветка сработает, не установлено. В [`internal/netcfg/testdata/PROVENANCE.md`](https://github.com/Iman/caspian/blob/main/internal/netcfg/testdata/PROVENANCE.md) записано наблюдение на целевом компьютере 30 августа 2026 года: `xray0` присутствовал в списке устройств NetworkManager при выключенной службе как `connected (externally)`. Почему так, здесь не установлено, а движок - не код этого проекта. Ни одна из веток не даёт утечки, и ни одна не зависит от знания того, какая из них сработает. Именно поэтому блокировка написана так, что называет только точку доступа и интернет-интерфейс.

<a id="the-dns-path-which-is-not-the-traffic-path"></a>
### Путь DNS, который не совпадает с путём трафика

Здесь чаще всего ошибаются. DNS-запрос клиента не просто разрешается. Его перехватывают.

```mermaid
flowchart TB
    ASK["A joined device asks whatever resolver it was told to use,<br/>or one hardcoded into it, on port 53"]
    ASK --> RD["nft prerouting on the hotspot:<br/>udp dport 53 and tcp dport 53 redirect to :53<br/>The destination address is rewritten to this box"]
    RD --> DM["dnsmasq, bound to the hotspot interface<br/>/run/caspian/dnsmasq.conf"]
    DM -->|"its only permitted upstream is a loopback address"| LD["the engine's DNS listener<br/>127.0.0.1:5354, inbound tag local-dns-in"]
    LD --> R1["rule ruleTagLocalDNS<br/>inboundTag local-dns-in, outbound dns-out"]
    R1 --> APP["the engine's DNS app<br/>resolvers from internal/xcfg/resolvers.go"]
    APP --> R2["rule ruleTagResolvers<br/>inboundTag resolver-in, outbound proxy.<br/>Above the private-address rule"]
    R2 --> OB["the outbound tagged proxy"]
    OB --> EXIT["the resolver chain, reached from the far end of the tunnel"]
```

Четыре свойства этой цепочки, и у каждого - то, что его обеспечивает.

Перенаправление переписывает адрес назначения, поэтому устройству с жёстко заданным резолвером отвечают здесь, а не выпускают к тому, что ему было указано. Сценарий: «a client cannot reach a resolver of its own choosing».

В предложении DHCP устройство с Caspian названо один раз, и никакой другой резолвер не назван. Это стоит отдельного сценария, потому что ошибка здесь не видна: перенаправление всё равно переписало бы пакеты, и в сети ничего не выглядело бы неправильно. Сценарий: «the box offers itself as the resolver and never names another».

`internal/hotspot` отклоняет для dnsmasq любой вышестоящий сервер, если это не адрес loopback. Не-loopback адрес означал бы запрос, уходящий из устройства мимо туннеля, для каждого имени, которое спрашивает любой клиент. Отвечает там приёмник движка, и `TestLocalDNSDefaultMatchesTheHotspotUpstream` не проходит, если два порта расходятся. [`docs/LAYOUT.md`](https://github.com/Iman/caspian/blob/main/docs/LAYOUT.md) называет эту пару той, что ломается незаметно: если порты разойдутся, у всех подключённых устройств перестанут разрешаться имена, хотя и точка доступа, и туннель будут выглядеть исправными.

Правило, отправляющее собственные запросы резолвера в туннель, стоит выше правила, отправляющего частные адреса напрямую. Поэтому резолвер с частным адресом всё равно достигается через туннель, а не в локальной сети. Обе половины закрепляют `TestLocalDNSQueriesCannotFallOutToTheUplink` и `TestPrivateRangesRouteDirect`.

Сама цепочка резолверов - это три оператора в трёх юрисдикциях: фильтрующая служба Quad9, вариант Cloudflare FAMILY и CleanBrowsing Security. В [`internal/xcfg/resolvers.go`](https://github.com/Iman/caspian/blob/main/internal/xcfg/resolvers.go) записано, почему выбран каждый и какой почти такой же адрес того же оператора намеренно не используется. Ни в одном значении по умолчанию нет резолвера Google, и `TestNoGoogleAnywhereInGeneratedConfigs` ищет его в каждом сгенерированном документе.

Другие порты обрабатываются, и один из них обработать нельзя:

```mermaid
flowchart LR
    DOT["DNS over TLS<br/>tcp 853"] --> REJ["reject with tcp reset,<br/>so the device falls back to port 53"]
    DOQ["DNS over QUIC<br/>udp 853"] --> DRP["drop"]
    DOH["DNS over HTTPS<br/>port 443"] --> CAR["carried through the tunnel like any HTTPS.<br/>Not a leak. Not visible to anything here."]
```

<!-- Caspian guide navigation -->

Руководства Caspian: [настройка и поддерживаемые протоколы](https://github.com/Iman/caspian/wiki/Home.ru) · [подмена SNI для обхода DPI: настройка и ограничения](https://github.com/Iman/caspian/wiki/SNI-Spoofing.ru).

<!-- English-source-sha256: 6a4d740f24a08d243a4a2c7eb298f002975b2536e04ba23a779d3ec4542b77d3 -->
