Feature: Pasting the newer methods and formats over HTTP

  # WireGuard, AmneziaWG, TUIC, AnyTLS, sing-box JSON and SIP008, through the
  # panel's own paste form. The refusals are asserted by their catalogue key.

  Background:
    Given I am signed in as the panel owner
    And I have a form token from "/"

  @ready @api-paste-method
  Scenario Outline: a pasted text is accepted and the server is named by its method
    When I paste <paste>
    Then response body should contain "<protocol> a.example.invalid"

    Examples:
      | paste               | protocol    |
      | a WireGuard file    | wireguard   |
      | an AmneziaWG file   | amneziawg   |
      | a TUIC link         | tuic        |
      | an AnyTLS link      | anytls      |
      | a sing-box document | trojan      |
      | a SIP008 document   | shadowsocks |

  @ready @api-paste-method
  Scenario Outline: a pasted method with its own server is accepted and named
    When I paste <paste>
    Then response body should contain "<server>"

    Examples:
      | paste                     | server                      |
      | a ShadowTLS sing-box pair | shadowtls a.example.invalid |
      | a NaiveProxy link         | naive a.example.invalid     |
      | a mieru link              | mieru a.example.invalid     |
      | a Juicity link            | juicity a.example.invalid   |
      | a Hysteria 1 link         | hysteria1 a.example.invalid |
      | a ShadowsocksR link       | ssr a.example.invalid       |
      | two Tor bridge lines      | tor 192.0.2.7               |
      | a DNS tunnel object       | dnstunnel a.example.invalid |

  @ready @api-paste-refused
  Scenario Outline: a text this box must not use is refused with its own message
    When I paste <paste>
    Then response body should carry the message "<message>"

    Examples:
      | paste                                      | message                        |
      | a WireGuard file with two peers            | problem.parse.peers.advice     |
      | a WireGuard file with a truncated key      | problem.parse.key.advice       |
      | a chained sing-box server                  | problem.parse.setting.advice   |
      | a SIP008 server with a plugin              | problem.parse.setting.advice   |
      | a ShadowTLS version 1 pair                 | problem.parse.setting.advice   |
      | a NaiveProxy link without a password       | problem.parse.value.advice     |
      | a mieru link with an unknown setting       | problem.parse.setting.advice   |
      | a Juicity link with a broken id            | problem.parse.value.advice     |
      | a Hysteria 1 faketcp link                  | problem.parse.setting.advice   |
      | a ShadowsocksR link with an unknown cipher | problem.parse.value.advice     |
      | a snowflake bridge line                    | problem.parse.snowflake.advice |
      | a DNS tunnel object without a key          | problem.parse.value.advice     |

  @ready @api-paste-persian
  Scenario: in Persian a two-peer file is refused in Persian
    Given I GET "/?lang=fa"
    When I paste a WireGuard file with two peers
    Then response body should carry the Persian message "problem.parse.peers.advice"

  @ready @api-paste-mixed
  Scenario: a list mixing old and new kinds keeps the server that was chosen
    Given the stored config mixes old and new kinds
    When I POST to "/select" with the form token and
      | name  | value |
      | entry | 1     |
    Then response code should be 303
    When I GET "/"
    Then response body should contain "trojan b.example.invalid"
    And the page lists 3 entries with entry 1 checked

  @ready @api-tor-missing
  Scenario: a box without tor says so and what to do
    When I paste two Tor bridge lines
    Then response body should carry the message "config.tor.start"
    Given the next start fails with "tor-not-installed"
    When I POST to "/power" with the form token and
      | name | value |
      | on   | 1     |
    And I GET "/"
    Then response body should carry the message "fault.tor.missing"

  @ready @api-unencrypted
  Scenario: a config with no encryption is accepted with a warning, and one with TLS has none
    When I paste a VLESS link with TLS
    Then response body should not carry the message "config.unencrypted"
    When I paste an unencrypted VLESS link
    Then response body should contain "vless 192.0.2.1"
    And response body should carry the message "config.unencrypted"
    Given I GET "/?lang=fa"
    Then response body should carry the Persian message "config.unencrypted"
