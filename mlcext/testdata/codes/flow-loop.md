---
doc_id: FB-QM-010
version: "1.0"
title: T
signatures:
  - field: sig_a
    who: A
    after: [sig_b]
  - field: sig_b
    who: B
    after: [sig_a]
---

[@#sig_a Unterschrift: A] [@#sig_b Unterschrift: B]
