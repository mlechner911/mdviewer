---
doc_id: XX-QM-001
title: [a, b]
watermark: Entwurf
status: draft
foo: bar
event_kinds: [OUT_OF_RANGE, NOPE]
meta:
  schema: other/v9
attachment_kind: toolongkind
attachment_once: maybe
schema: 12
profile:
  appears: [x]
  orientation: text
  adapt:
    - name: haus
      note: Name des Hauses
    - name: haus
      note: doppelt
    - name: Bad Name
      note: x
    - name: ohne_note
    - note: ohne name
    - name: unbenutzt
      note: steht nicht im Text
  keep: nope
  extra: 1
signatures:
  - field: sig_qmb
    who: QMB
    after: [sig_x]
    requires: [nichtda]
    bogus: 1
  - field: sig_qmb
  - who: Leitung
  - field: sig_nope
    who: x
---

# Titel [@#imkopf ____]

**Dokumenten-ID:** SOP-QM-009
**Version:** 2.0
**Gültig ab:** 01.01.2026

{{haus}} {{version}} {{kennung}} {{wasanderes}}

[@#ereignis ____________] [@#ereignis ____________]
[@#a.b ____] [@#a ____] [@Ja|Nein] [@#bäd ____]
[@#datum TT.MM.JJJJ=01\.01\.20261] [@Dies ist ein sehr langer Text ohne Unterstrich und kein Muster mehr]
[@#dup TT.MM.JJJJ] [@#dup HH:MM] [@#dup2 ____] [@#dup2]
[@#sig_qmb Unterschrift: QMB] [@#sig_qmb Unterschrift: QMB] [@#sig_frei Unterschrift: Zeuge]
[@#haken ✔ ____]

漢 <!--! offen

![Foto|abc](a.png) ![Foto|0](a.png) ![Foto|500%](a.png)

<img src="a.png">

<div>Block</div>

Text <span>x</span>

[@#offen ____
