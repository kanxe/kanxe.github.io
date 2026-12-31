import VersoManual

open Verso.Genre Manual
open Verso.Genre.Manual.InlineLean

#doc (Manual) "合取的交换律" =>

从两个命题同时成立，可以推出它们按相反顺序也同时成立。点击下方的 constructor，可以查看拆分后的两个目标。

```lean
theorem swapAnd
    (P Q : Prop)
    (h : P ∧ Q) :
    Q ∧ P := by
  constructor
  · exact h.right
  · exact h.left
```

第一步把目标拆成两个子目标。原假设的右分量证明第一个子目标，左分量证明第二个。
