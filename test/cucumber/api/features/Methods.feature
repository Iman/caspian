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

  @ready @api-paste-refused
  Scenario Outline: a text this box must not use is refused with its own message
    When I paste <paste>
    Then response body should carry the message "<message>"

    Examples:
      | paste                                 | message                      |
      | a WireGuard file with two peers       | problem.parse.peers.advice   |
      | a WireGuard file with a truncated key | problem.parse.key.advice     |
      | a chained sing-box server             | problem.parse.setting.advice |
      | a SIP008 server with a plugin         | problem.parse.setting.advice |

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
