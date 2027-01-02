# PostScript 操作符覆盖矩阵

> 状态：清单基线，待逐项对照 Adobe PostScript Language Reference, Third Edition 校订。  
> 本文不宣称当前操作符已实现。只有达到 `conformant` 才计入严格语义覆盖率。规范基线采用 Adobe *PostScript Language Reference*, Third Edition（PLRM3）；未标注为 Level 2/3 的标准特性按 Level 1 处理。语言功能总表见 `POSTSCRIPT_LANGUAGE_COVERAGE.md`。

## 状态定义

| 状态 | 含义 |
| --- | --- |
| not-started | 尚未分析或实现 |
| specified | 已记录规范、参数、栈效果和错误 |
| implemented | 已有实现，测试/语义验证不完整 |
| tested | 模块测试通过，仍有规范差异待核对 |
| conformant | 关键规范行为、错误和边界均有测试 |
| unsupported | 明确不支持并记录原因 |

## 功能域清单（初始索引）

下表是开发分组索引，不是规范完整性声明。正式逐项清单需在 P0/P4/P7/P8 对照规范逐条补齐。

| Domain | 代表性操作符 | Level | Package | Status |
| --- | --- | --- | --- | --- |
| Arithmetic | add, div, idiv, mod, mul, sub, neg, abs, ceiling, floor, round, truncate, sqrt, exp, ln, log, sin, cos, atan | 1 | operators/arithmetic | not-started |
| Comparison / Boolean | eq, ne, gt, ge, lt, le, and, or, xor, not, bitshift | 1 | operators/relational | not-started |
| Stack | dup, exch, pop, clear, count, index, roll, copy, mark, cleartomark, counttomark | 1 | operators/stack | not-started |
| Dictionary | dict, begin, end, def, load, store, get, put, known, where, currentdict, countdictstack, dictstack, maxlength | 1 | operators/dictionary | not-started |
| Array | array, length, get, put, getinterval, putinterval, aload, astore, forall | 1 | operators/array | not-started |
| String | string, length, get, put, getinterval, putinterval, copy, anchorsearch, search, token | 1 | operators/string | not-started |
| Control | exec, if, ifelse, for, repeat, loop, exit, stop, stopped, countexecstack, execstack | 1 | operators/control | not-started |
| Type / Access | type, cvx, cvlit, xcheck, executeonly, noaccess, readonly, rcheck, wcheck | 1 | operators/type | not-started |
| VM Save / Restore | save, restore | 1 | vm | implemented (PARTIAL) | Save tokens have savetype and nested invalidation checks; restore does not yet roll back VM heap allocations or dictionary mutations. |
| File / Stream | file, closefile, read, readhexstring, readline, write, writestring, flush, flushfile, status | 1 | operators/file | not-started |
| Graphics State | gsave, grestore, initgraphics, setlinewidth, setlinecap, setlinejoin, setmiterlimit, setdash, setgray, setrgbcolor | 1 | operators/graphics | not-started |
| Path / Painting | newpath, moveto, rmoveto, lineto, rlineto, curveto, closepath, stroke, fill, eofill, clip, eoclip, rectfill, rectstroke | 1 | operators/graphics | not-started |
| Text / Font | findfont, scalefont, setfont, show, stringwidth, moveto, charpath | 1 | operators/font | not-started |
| Level 2 additions | color spaces, patterns, forms, image/filter and resource operators | 2 | domain packages | not-started |
| Level 3 additions | advanced color/imaging and Level 3 operators including relevant DeviceN behavior | 3 | domain packages | not-started |

## 逐项记录模板

规范核对时，为每个操作符补充独立记录或结构化表格字段：

- Name / LanguageLevel / Domain
- Specification section
- Operand types and stack effect
- Side effects and access checks
- Standard errors
- Implementation package and test location
- Status and known deviations

## 统计规则

- 名称已注册但行为不完整：不计入严格覆盖率。
- 部分支持必须注明缺失语义，不得标记 conformant。
- Level 2/3 需区分操作符是否引入于该级别，以及设备是否具备对应能力。
- 每次更新需记录清单版本和核对依据。


## Increment 89 implementation note (2026-12-18)

The arithmetic domain has an initial implementation slice in `vm/operator.go`: `neg`, `abs`, `ceiling`, `floor`, `round`, `truncate`, `sqrt`, `ln`, `log`, `sin`, and `cos` are registered in the standard VM registry. Regression cases are appended to `vm/vm_test.go`. The domain row above remains a baseline inventory, not a claim that all listed arithmetic operators are implemented or conformant. This increment is `implemented` pending actual execution; it is not `tested` or `conformant` yet.


## Increment 90 implementation note (2026-12-18)

The arithmetic domain now also has an initial VM implementation of `idiv` and `mod` in `vm/operator.go`, with regression cases in `vm/vm_test.go`. This is implementation-only status pending execution and PLRM conformance review; the domain inventory above must not be read as claiming the entire arithmetic family is implemented.


## Increment 1535 — `round` semantic checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `round` | 1 | Arithmetic | tested | PLRM tie returns the greater integer; real operands retain real result type; adjacent float64 values around positive/negative ties and the negative half boundary are regression-tested in `vm/vm_test.go`. | Complete PLRM error taxonomy and remaining arithmetic-domain cross-operator audit before `conformant`. |

Normative basis: Adobe *PostScript Language Reference*, Third Edition, `round` entry (PDF page 666): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=666. The `round` operator states that an exact tie returns the greater of the two nearest integers and that the result type matches the operand. This checkpoint does not mark the entire arithmetic domain conformant.


## Increment 1536 — `atan` axis and signed-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `atan` | 1 | Arithmetic | tested | Four quadrants, all cardinal axes, positive/negative real-zero numerator cases, and negative real-zero denominator cases are exercised in the existing `vm/vm_test.go` table; result is expressed in degrees. | Complete PLRM error taxonomy and remaining arithmetic-domain cross-operator audit before `conformant`. |

Normative basis: Adobe *PostScript Language Reference*, Third Edition, `atan` entry (PDF page 549): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=549. This is an operator-level regression checkpoint, not a claim that the full arithmetic domain is conformant.


## Increment 1537 — `exp` signed-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Signed-zero base cases for positive odd/even integer exponents; negative-zero sign preserved for odd power. | Complete PLRM domain/range and error taxonomy audit before `conformant`. |

Normative reference: Adobe *PostScript Language Reference*, Third Edition, `exp` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=551. This is a targeted semantic checkpoint only.


## Increment 1538 — `exp` real-integer exponent and underflow checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Negative bases with even/odd integer-valued real exponents; positive finite underflow to zero. | Full PLRM numeric range, precision and error taxonomy audit before `conformant`. |

This is targeted coverage, not a claim of complete `exp` conformance.


## Increment 1539 — `exp` negative-zero negative-exponent checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Negative-zero base with negative even/odd exponents rejects non-finite results atomically. | Complete PLRM domain/range and error taxonomy audit before `conformant`. |

Targeted error-path coverage only; not full `exp` conformance.


## Increment 1540 — `exp` non-finite input checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | NaN base/exponent and negative-infinite exponent are rejected atomically. | Full PLRM domain/range, precision and error taxonomy audit before `conformant`. |

Targeted invalid-input coverage only; not full `exp` conformance.


## Increment 1541 — rounding negative-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `round`, `truncate` | 1 | Arithmetic | tested | Negative fractional values that round to zero preserve the negative-zero sign. | Audit complete PLRM numeric domain, type, and error behavior before marking conformant. |

Targeted signed-zero checkpoint only; not full operator conformance.


## Increment 1542 — rounding signed-zero input checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `floor`, `round`, `truncate` | 1 | Arithmetic | tested | Positive and negative real-zero inputs preserve their sign across all four operators. | Complete PLRM type/domain/range audit before marking conformant. |

Targeted signed-zero checkpoint only; not full operator conformance.


## Increment 1543 — directed rounding boundaries

| Operators | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `floor`, `round`, `truncate` | 1 | Arithmetic | tested | 26 positive/negative fractional and integral boundary cases, including signed-zero outputs. | Full PLRM audit remains open. |
# PostScript 操作符覆盖矩阵

> 状态：清单基线，待逐项对照 Adobe PostScript Language Reference, Third Edition 校订。  
> 本文不宣称当前操作符已实现。只有达到 `conformant` 才计入严格语义覆盖率。

## 状态定义

| 状态 | 含义 |
| --- | --- |
| not-started | 尚未分析或实现 |
| specified | 已记录规范、参数、栈效果和错误 |
| implemented | 已有实现，测试/语义验证不完整 |
| tested | 模块测试通过，仍有规范差异待核对 |
| conformant | 关键规范行为、错误和边界均有测试 |
| unsupported | 明确不支持并记录原因 |

## 功能域清单（初始索引）

下表是开发分组索引，不是规范完整性声明。正式逐项清单需在 P0/P4/P7/P8 对照规范逐条补齐。

| Domain | 代表性操作符 | Level | Package | Status |
| --- | --- | --- | --- | --- |
| Arithmetic | add, div, idiv, mod, mul, sub, neg, abs, ceiling, floor, round, truncate, sqrt, exp, ln, log, sin, cos, atan | 1 | operators/arithmetic | not-started |
| Comparison / Boolean | eq, ne, gt, ge, lt, le, and, or, xor, not, bitshift | 1 | operators/relational | not-started |
| Stack | dup, exch, pop, clear, count, index, roll, copy, mark, cleartomark, counttomark | 1 | operators/stack | not-started |
| Dictionary | dict, begin, end, def, load, store, get, put, known, where, currentdict, countdictstack, dictstack, maxlength | 1 | operators/dictionary | not-started |
| Array | array, length, get, put, getinterval, putinterval, aload, astore, forall | 1 | operators/array | not-started |
| String | string, length, get, put, getinterval, putinterval, copy, anchorsearch, search, token | 1 | operators/string | not-started |
| Control | exec, if, ifelse, for, repeat, loop, exit, stop, stopped, countexecstack, execstack | 1 | operators/control | not-started |
| Type / Access | type, cvx, cvlit, xcheck, executeonly, noaccess, readonly, rcheck, wcheck | 1 | operators/type | not-started |
| File / Stream | file, closefile, read, readhexstring, readline, write, writestring, flush, flushfile, status | 1 | operators/file | not-started |
| Graphics State | gsave, grestore, initgraphics, setlinewidth, setlinecap, setlinejoin, setmiterlimit, setdash, setgray, setrgbcolor | 1 | operators/graphics | not-started |
| Path / Painting | newpath, moveto, rmoveto, lineto, rlineto, curveto, closepath, stroke, fill, eofill, clip, eoclip, rectfill, rectstroke | 1 | operators/graphics | not-started |
| Text / Font | findfont, scalefont, setfont, show, stringwidth, moveto, charpath | 1 | operators/font | not-started |
| Level 2 additions | color spaces, patterns, forms, image/filter and resource operators | 2 | domain packages | not-started |
| Level 3 additions | advanced color/imaging and Level 3 operators including relevant DeviceN behavior | 3 | domain packages | not-started |

## 逐项记录模板

规范核对时，为每个操作符补充独立记录或结构化表格字段：

- Name / LanguageLevel / Domain
- Specification section
- Operand types and stack effect
- Side effects and access checks
- Standard errors
- Implementation package and test location
- Status and known deviations

## 统计规则

- 名称已注册但行为不完整：不计入严格覆盖率。
- 部分支持必须注明缺失语义，不得标记 conformant。
- Level 2/3 需区分操作符是否引入于该级别，以及设备是否具备对应能力。
- 每次更新需记录清单版本和核对依据。


## Increment 89 implementation note (2026-12-18)

The arithmetic domain has an initial implementation slice in `vm/operator.go`: `neg`, `abs`, `ceiling`, `floor`, `round`, `truncate`, `sqrt`, `ln`, `log`, `sin`, and `cos` are registered in the standard VM registry. Regression cases are appended to `vm/vm_test.go`. The domain row above remains a baseline inventory, not a claim that all listed arithmetic operators are implemented or conformant. This increment is `implemented` pending actual execution; it is not `tested` or `conformant` yet.


## Increment 90 implementation note (2026-12-18)

The arithmetic domain now also has an initial VM implementation of `idiv` and `mod` in `vm/operator.go`, with regression cases in `vm/vm_test.go`. This is implementation-only status pending execution and PLRM conformance review; the domain inventory above must not be read as claiming the entire arithmetic family is implemented.


## Increment 1535 — `round` semantic checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `round` | 1 | Arithmetic | tested | PLRM tie returns the greater integer; real operands retain real result type; adjacent float64 values around positive/negative ties and the negative half boundary are regression-tested in `vm/vm_test.go`. | Complete PLRM error taxonomy and remaining arithmetic-domain cross-operator audit before `conformant`. |

Normative basis: Adobe *PostScript Language Reference*, Third Edition, `round` entry (PDF page 666): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=666. The `round` operator states that an exact tie returns the greater of the two nearest integers and that the result type matches the operand. This checkpoint does not mark the entire arithmetic domain conformant.


## Increment 1536 — `atan` axis and signed-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `atan` | 1 | Arithmetic | tested | Four quadrants, all cardinal axes, positive/negative real-zero numerator cases, and negative real-zero denominator cases are exercised in the existing `vm/vm_test.go` table; result is expressed in degrees. | Complete PLRM error taxonomy and remaining arithmetic-domain cross-operator audit before `conformant`. |

Normative basis: Adobe *PostScript Language Reference*, Third Edition, `atan` entry (PDF page 549): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=549. This is an operator-level regression checkpoint, not a claim that the full arithmetic domain is conformant.


## Increment 1537 — `exp` signed-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Signed-zero base cases for positive odd/even integer exponents; negative-zero sign preserved for odd power. | Complete PLRM domain/range and error taxonomy audit before `conformant`. |

Normative reference: Adobe *PostScript Language Reference*, Third Edition, `exp` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=551. This is a targeted semantic checkpoint only.


## Increment 1538 — `exp` real-integer exponent and underflow checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Negative bases with even/odd integer-valued real exponents; positive finite underflow to zero. | Full PLRM numeric range, precision and error taxonomy audit before `conformant`. |

This is targeted coverage, not a claim of complete `exp` conformance.


## Increment 1539 — `exp` negative-zero negative-exponent checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Negative-zero base with negative even/odd exponents rejects non-finite results atomically. | Complete PLRM domain/range and error taxonomy audit before `conformant`. |

Targeted error-path coverage only; not full `exp` conformance.


## Increment 1540 — `exp` non-finite input checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | NaN base/exponent and negative-infinite exponent are rejected atomically. | Full PLRM domain/range, precision and error taxonomy audit before `conformant`. |

Targeted invalid-input coverage only; not full `exp` conformance.


## Increment 1541 — rounding negative-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `round`, `truncate` | 1 | Arithmetic | tested | Negative fractional values that round to zero preserve the negative-zero sign. | Audit complete PLRM numeric domain, type, and error behavior before marking conformant. |

Targeted signed-zero checkpoint only; not full operator conformance.


## Increment 1542 — rounding signed-zero input checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `floor`, `round`, `truncate` | 1 | Arithmetic | tested | Positive and negative real-zero inputs preserve their sign across all four operators. | Complete PLRM type/domain/range audit before marking conformant. |

Targeted signed-zero checkpoint only; not full operator conformance.


## Increment 1543 — directed rounding boundaries

| Operators | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `floor`, `round`, `truncate` | 1 | Arithmetic | tested | 26 positive/negative fractional and integral boundary cases, including signed-zero outputs. | Full PLRM audit remains open. |


## Increment 1591 — xcheck / rcheck / wcheck

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| xcheck | 1 | Type / Access | tested | CI #4183 passes; checks executable names, operators, procedures, and executable arrays/strings; scalar objects remain non-executable even if a malformed internal flag is set. | Full PLRM edge-case/error audit before conformant. |
| rcheck | 1 | Type / Access | tested | CI #4183 passes; reports read permission for arrays, strings, and dictionaries; execute-only/no-access composites are unreadable; scalar objects are readable. | Full PLRM error taxonomy audit before conformant. |
| wcheck | 1 | Type / Access | tested | CI #4183 passes; reports write permission only for read-write arrays, strings, and dictionaries; scalar objects are not writable. | Full PLRM error taxonomy audit before conformant. |

These are targeted implementation checkpoints, not a claim that the Type / Access domain is fully supported.
# PostScript 操作符覆盖矩阵

> 状态：清单基线，待逐项对照 Adobe PostScript Language Reference, Third Edition 校订。  
> 本文不宣称当前操作符已实现。只有达到 `conformant` 才计入严格语义覆盖率。

## 状态定义

| 状态 | 含义 |
| --- | --- |
| not-started | 尚未分析或实现 |
| specified | 已记录规范、参数、栈效果和错误 |
| implemented | 已有实现，测试/语义验证不完整 |
| tested | 模块测试通过，仍有规范差异待核对 |
| conformant | 关键规范行为、错误和边界均有测试 |
| unsupported | 明确不支持并记录原因 |

## 功能域清单（初始索引）

下表是开发分组索引，不是规范完整性声明。正式逐项清单需在 P0/P4/P7/P8 对照规范逐条补齐。

| Domain | 代表性操作符 | Level | Package | Status |
| --- | --- | --- | --- | --- |
| Arithmetic | add, div, idiv, mod, mul, sub, neg, abs, ceiling, floor, round, truncate, sqrt, exp, ln, log, sin, cos, atan | 1 | operators/arithmetic | not-started |
| Comparison / Boolean | eq, ne, gt, ge, lt, le, and, or, xor, not, bitshift | 1 | operators/relational | not-started |
| Stack | dup, exch, pop, clear, count, index, roll, copy, mark, cleartomark, counttomark | 1 | operators/stack | not-started |
| Dictionary | dict, begin, end, def, load, store, get, put, known, where, currentdict, countdictstack, dictstack, maxlength | 1 | operators/dictionary | not-started |
| Array | array, length, get, put, getinterval, putinterval, aload, astore, forall | 1 | operators/array | not-started |
| String | string, length, get, put, getinterval, putinterval, copy, anchorsearch, search, token | 1 | operators/string | not-started |
| Control | exec, if, ifelse, for, repeat, loop, exit, stop, stopped, countexecstack, execstack | 1 | operators/control | not-started |
| Type / Access | type, cvx, cvlit, xcheck, executeonly, noaccess, readonly, rcheck, wcheck | 1 | operators/type | not-started |
| File / Stream | file, closefile, read, readhexstring, readline, write, writestring, flush, flushfile, status | 1 | operators/file | not-started |
| Graphics State | gsave, grestore, initgraphics, setlinewidth, setlinecap, setlinejoin, setmiterlimit, setdash, setgray, setrgbcolor | 1 | operators/graphics | not-started |
| Path / Painting | newpath, moveto, rmoveto, lineto, rlineto, curveto, closepath, stroke, fill, eofill, clip, eoclip, rectfill, rectstroke | 1 | operators/graphics | not-started |
| Text / Font | findfont, scalefont, setfont, show, stringwidth, moveto, charpath | 1 | operators/font | not-started |
| Level 2 additions | color spaces, patterns, forms, image/filter and resource operators | 2 | domain packages | not-started |
| Level 3 additions | advanced color/imaging and Level 3 operators including relevant DeviceN behavior | 3 | domain packages | not-started |

## 逐项记录模板

规范核对时，为每个操作符补充独立记录或结构化表格字段：

- Name / LanguageLevel / Domain
- Specification section
- Operand types and stack effect
- Side effects and access checks
- Standard errors
- Implementation package and test location
- Status and known deviations

## 统计规则

- 名称已注册但行为不完整：不计入严格覆盖率。
- 部分支持必须注明缺失语义，不得标记 conformant。
- Level 2/3 需区分操作符是否引入于该级别，以及设备是否具备对应能力。
- 每次更新需记录清单版本和核对依据。


## Increment 89 implementation note (2026-12-18)

The arithmetic domain has an initial implementation slice in `vm/operator.go`: `neg`, `abs`, `ceiling`, `floor`, `round`, `truncate`, `sqrt`, `ln`, `log`, `sin`, and `cos` are registered in the standard VM registry. Regression cases are appended to `vm/vm_test.go`. The domain row above remains a baseline inventory, not a claim that all listed arithmetic operators are implemented or conformant. This increment is `implemented` pending actual execution; it is not `tested` or `conformant` yet.


## Increment 90 implementation note (2026-12-18)

The arithmetic domain now also has an initial VM implementation of `idiv` and `mod` in `vm/operator.go`, with regression cases in `vm/vm_test.go`. This is implementation-only status pending execution and PLRM conformance review; the domain inventory above must not be read as claiming the entire arithmetic family is implemented.


## Increment 1535 — `round` semantic checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `round` | 1 | Arithmetic | tested | PLRM tie returns the greater integer; real operands retain real result type; adjacent float64 values around positive/negative ties and the negative half boundary are regression-tested in `vm/vm_test.go`. | Complete PLRM error taxonomy and remaining arithmetic-domain cross-operator audit before `conformant`. |

Normative basis: Adobe *PostScript Language Reference*, Third Edition, `round` entry (PDF page 666): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=666. The `round` operator states that an exact tie returns the greater of the two nearest integers and that the result type matches the operand. This checkpoint does not mark the entire arithmetic domain conformant.


## Increment 1536 — `atan` axis and signed-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `atan` | 1 | Arithmetic | tested | Four quadrants, all cardinal axes, positive/negative real-zero numerator cases, and negative real-zero denominator cases are exercised in the existing `vm/vm_test.go` table; result is expressed in degrees. | Complete PLRM error taxonomy and remaining arithmetic-domain cross-operator audit before `conformant`. |

Normative basis: Adobe *PostScript Language Reference*, Third Edition, `atan` entry (PDF page 549): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=549. This is an operator-level regression checkpoint, not a claim that the full arithmetic domain is conformant.


## Increment 1537 — `exp` signed-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Signed-zero base cases for positive odd/even integer exponents; negative-zero sign preserved for odd power. | Complete PLRM domain/range and error taxonomy audit before `conformant`. |

Normative reference: Adobe *PostScript Language Reference*, Third Edition, `exp` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=551. This is a targeted semantic checkpoint only.


## Increment 1538 — `exp` real-integer exponent and underflow checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Negative bases with even/odd integer-valued real exponents; positive finite underflow to zero. | Full PLRM numeric range, precision and error taxonomy audit before `conformant`. |

This is targeted coverage, not a claim of complete `exp` conformance.


## Increment 1539 — `exp` negative-zero negative-exponent checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Negative-zero base with negative even/odd exponents rejects non-finite results atomically. | Complete PLRM domain/range and error taxonomy audit before `conformant`. |

Targeted error-path coverage only; not full `exp` conformance.


## Increment 1540 — `exp` non-finite input checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | NaN base/exponent and negative-infinite exponent are rejected atomically. | Full PLRM domain/range, precision and error taxonomy audit before `conformant`. |

Targeted invalid-input coverage only; not full `exp` conformance.


## Increment 1541 — rounding negative-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `round`, `truncate` | 1 | Arithmetic | tested | Negative fractional values that round to zero preserve the negative-zero sign. | Audit complete PLRM numeric domain, type, and error behavior before marking conformant. |

Targeted signed-zero checkpoint only; not full operator conformance.


## Increment 1542 — rounding signed-zero input checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `floor`, `round`, `truncate` | 1 | Arithmetic | tested | Positive and negative real-zero inputs preserve their sign across all four operators. | Complete PLRM type/domain/range audit before marking conformant. |

Targeted signed-zero checkpoint only; not full operator conformance.


## Increment 1543 — directed rounding boundaries

| Operators | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `floor`, `round`, `truncate` | 1 | Arithmetic | tested | 26 positive/negative fractional and integral boundary cases, including signed-zero outputs. | Full PLRM audit remains open. |
# PostScript 操作符覆盖矩阵

> 状态：清单基线，待逐项对照 Adobe PostScript Language Reference, Third Edition 校订。  
> 本文不宣称当前操作符已实现。只有达到 `conformant` 才计入严格语义覆盖率。

## 状态定义

| 状态 | 含义 |
| --- | --- |
| not-started | 尚未分析或实现 |
| specified | 已记录规范、参数、栈效果和错误 |
| implemented | 已有实现，测试/语义验证不完整 |
| tested | 模块测试通过，仍有规范差异待核对 |
| conformant | 关键规范行为、错误和边界均有测试 |
| unsupported | 明确不支持并记录原因 |

## 功能域清单（初始索引）

下表是开发分组索引，不是规范完整性声明。正式逐项清单需在 P0/P4/P7/P8 对照规范逐条补齐。

| Domain | 代表性操作符 | Level | Package | Status |
| --- | --- | --- | --- | --- |
| Arithmetic | add, div, idiv, mod, mul, sub, neg, abs, ceiling, floor, round, truncate, sqrt, exp, ln, log, sin, cos, atan | 1 | operators/arithmetic | not-started |
| Comparison / Boolean | eq, ne, gt, ge, lt, le, and, or, xor, not, bitshift | 1 | operators/relational | not-started |
| Stack | dup, exch, pop, clear, count, index, roll, copy, mark, cleartomark, counttomark | 1 | operators/stack | not-started |
| Dictionary | dict, begin, end, def, load, store, get, put, known, where, currentdict, countdictstack, dictstack, maxlength | 1 | operators/dictionary | not-started |
| Array | array, length, get, put, getinterval, putinterval, aload, astore, forall | 1 | operators/array | not-started |
| String | string, length, get, put, getinterval, putinterval, copy, anchorsearch, search, token | 1 | operators/string | not-started |
| Control | exec, if, ifelse, for, repeat, loop, exit, stop, stopped, countexecstack, execstack | 1 | operators/control | not-started |
| Type / Access | type, cvx, cvlit, xcheck, executeonly, noaccess, readonly, rcheck, wcheck | 1 | operators/type | not-started |
| File / Stream | file, closefile, read, readhexstring, readline, write, writestring, flush, flushfile, status | 1 | operators/file | not-started |
| Graphics State | gsave, grestore, initgraphics, setlinewidth, setlinecap, setlinejoin, setmiterlimit, setdash, setgray, setrgbcolor | 1 | operators/graphics | not-started |
| Path / Painting | newpath, moveto, rmoveto, lineto, rlineto, curveto, closepath, stroke, fill, eofill, clip, eoclip, rectfill, rectstroke | 1 | operators/graphics | not-started |
| Text / Font | findfont, scalefont, setfont, show, stringwidth, moveto, charpath | 1 | operators/font | not-started |
| Level 2 additions | color spaces, patterns, forms, image/filter and resource operators | 2 | domain packages | not-started |
| Level 3 additions | advanced color/imaging and Level 3 operators including relevant DeviceN behavior | 3 | domain packages | not-started |

## 逐项记录模板

规范核对时，为每个操作符补充独立记录或结构化表格字段：

- Name / LanguageLevel / Domain
- Specification section
- Operand types and stack effect
- Side effects and access checks
- Standard errors
- Implementation package and test location
- Status and known deviations

## 统计规则

- 名称已注册但行为不完整：不计入严格覆盖率。
- 部分支持必须注明缺失语义，不得标记 conformant。
- Level 2/3 需区分操作符是否引入于该级别，以及设备是否具备对应能力。
- 每次更新需记录清单版本和核对依据。


## Increment 89 implementation note (2026-12-18)

The arithmetic domain has an initial implementation slice in `vm/operator.go`: `neg`, `abs`, `ceiling`, `floor`, `round`, `truncate`, `sqrt`, `ln`, `log`, `sin`, and `cos` are registered in the standard VM registry. Regression cases are appended to `vm/vm_test.go`. The domain row above remains a baseline inventory, not a claim that all listed arithmetic operators are implemented or conformant. This increment is `implemented` pending actual execution; it is not `tested` or `conformant` yet.


## Increment 90 implementation note (2026-12-18)

The arithmetic domain now also has an initial VM implementation of `idiv` and `mod` in `vm/operator.go`, with regression cases in `vm/vm_test.go`. This is implementation-only status pending execution and PLRM conformance review; the domain inventory above must not be read as claiming the entire arithmetic family is implemented.


## Increment 1535 — `round` semantic checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `round` | 1 | Arithmetic | tested | PLRM tie returns the greater integer; real operands retain real result type; adjacent float64 values around positive/negative ties and the negative half boundary are regression-tested in `vm/vm_test.go`. | Complete PLRM error taxonomy and remaining arithmetic-domain cross-operator audit before `conformant`. |

Normative basis: Adobe *PostScript Language Reference*, Third Edition, `round` entry (PDF page 666): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=666. The `round` operator states that an exact tie returns the greater of the two nearest integers and that the result type matches the operand. This checkpoint does not mark the entire arithmetic domain conformant.


## Increment 1536 — `atan` axis and signed-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `atan` | 1 | Arithmetic | tested | Four quadrants, all cardinal axes, positive/negative real-zero numerator cases, and negative real-zero denominator cases are exercised in the existing `vm/vm_test.go` table; result is expressed in degrees. | Complete PLRM error taxonomy and remaining arithmetic-domain cross-operator audit before `conformant`. |

Normative basis: Adobe *PostScript Language Reference*, Third Edition, `atan` entry (PDF page 549): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=549. This is an operator-level regression checkpoint, not a claim that the full arithmetic domain is conformant.


## Increment 1537 — `exp` signed-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Signed-zero base cases for positive odd/even integer exponents; negative-zero sign preserved for odd power. | Complete PLRM domain/range and error taxonomy audit before `conformant`. |

Normative reference: Adobe *PostScript Language Reference*, Third Edition, `exp` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=551. This is a targeted semantic checkpoint only.


## Increment 1538 — `exp` real-integer exponent and underflow checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Negative bases with even/odd integer-valued real exponents; positive finite underflow to zero. | Full PLRM numeric range, precision and error taxonomy audit before `conformant`. |

This is targeted coverage, not a claim of complete `exp` conformance.


## Increment 1539 — `exp` negative-zero negative-exponent checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | Negative-zero base with negative even/odd exponents rejects non-finite results atomically. | Complete PLRM domain/range and error taxonomy audit before `conformant`. |

Targeted error-path coverage only; not full `exp` conformance.


## Increment 1540 — `exp` non-finite input checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `exp` | 1 | Arithmetic | tested | NaN base/exponent and negative-infinite exponent are rejected atomically. | Full PLRM domain/range, precision and error taxonomy audit before `conformant`. |

Targeted invalid-input coverage only; not full `exp` conformance.


## Increment 1541 — rounding negative-zero checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `round`, `truncate` | 1 | Arithmetic | tested | Negative fractional values that round to zero preserve the negative-zero sign. | Audit complete PLRM numeric domain, type, and error behavior before marking conformant. |

Targeted signed-zero checkpoint only; not full operator conformance.


## Increment 1542 — rounding signed-zero input checkpoint

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `floor`, `round`, `truncate` | 1 | Arithmetic | tested | Positive and negative real-zero inputs preserve their sign across all four operators. | Complete PLRM type/domain/range audit before marking conformant. |

Targeted signed-zero checkpoint only; not full operator conformance.


## Increment 1543 — directed rounding boundaries

| Operators | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `ceiling`, `floor`, `round`, `truncate` | 1 | Arithmetic | tested | 26 positive/negative fractional and integral boundary cases, including signed-zero outputs. | Full PLRM audit remains open. |


## Increment 1591 — xcheck / rcheck / wcheck

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| xcheck | 1 | Type / Access | tested | CI #4183 passes; checks executable names, operators, procedures, and executable arrays/strings; scalar objects remain non-executable even if a malformed internal flag is set. | Full PLRM edge-case/error audit before conformant. |
| rcheck | 1 | Type / Access | tested | CI #4183 passes; reports read permission for arrays, strings, and dictionaries; execute-only/no-access composites are unreadable; scalar objects are readable. | Full PLRM error taxonomy audit before conformant. |
| wcheck | 1 | Type / Access | tested | CI #4183 passes; reports write permission only for read-write arrays, strings, and dictionaries; scalar objects are not writable. | Full PLRM error taxonomy audit before conformant. |

These are targeted implementation checkpoints, not a claim that the Type / Access domain is fully supported.


## Increment 1592 — string-form token

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| token (string form) | 1 | String / Parsing | implemented | Parses one scalar or balanced composite, returns a shared post-string view with inherited access and true; returns false for no token; preserves input on errors/overflow. | Hosted CI and file-form support after runtime File objects exist; full PLRM error audit before conformant. |

The file-form overload is deferred to a separate streaming-tokenization increment; runtime File objects exist, but delimiter pushback and stack rollback need dedicated coverage.


## Increment 1594 — file byte operators (CI pending)

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| read | 1 | File / Stream | implemented | Reads one byte from a caller-provided object.File; returns integer true or false at EOF. | Hosted CI and PLRM error/stream semantics audit. |
| write | 1 | File / Stream | implemented | Writes one byte after validating integer range 0..255. | Hosted CI, short-write/error behavior audit. |
| closefile | 1 | File / Stream | implemented | Closes caller-provided file and consumes the operand after successful close. | Hosted CI and close-error semantics audit. |

These operators do not open paths or grant filesystem access; callers must provide an authorized object.File.

## Increment 1596 — File type and access checks

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| type (FileKind) | 1 | Type | implemented | File objects report `filetype`. | Hosted CI and full type error audit. |
| rcheck (FileKind) | 1 | Type / Access | implemented | True for open read-only/read-write files; false for write-only and closed files. | Hosted CI and full PLRM error audit. |
| wcheck (FileKind) | 1 | Type / Access | implemented | True for open write-only/read-write files; false for read-only and closed files. | Hosted CI and full PLRM error audit. |
| eq (FileKind) | 1 | Relational | implemented | Compares runtime File identity, not deep host I/O state. | Hosted CI and full PLRM identity audit. |


## Increment 1595 — hexadecimal and line-oriented file reads (CI pending)

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| readhexstring | 1 | File / Stream | implemented | Skips PostScript whitespace, decodes upper/lowercase hex, pads an odd final nibble at EOF, returns actual-length substring and completion boolean. | Hosted CI and PLRM malformed-input/EOF audit. |
| readline | 1 | File / Stream | implemented | Reads LF/CR/CRLF-terminated lines, strips terminators, preserves a non-LF byte after bare CR, and stops at destination capacity. | Hosted CI and PLRM full-line/buffer error audit. |

These operators consume only caller-authorized object.File values and writable PostScript string objects.


## Increment 1597 — readstring (CI pending)

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| readstring | 1 | File / Stream | implemented | Reads bytes until the target is full or EOF; returns actual-length substring and completion boolean; preserves the unwritten suffix. | Hosted CI and full PLRM I/O error semantics audit. |


## Increment 1598 — string write operators (CI pending)

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| writestring | 1 | File / Stream | implemented | Writes readable PostScript string bytes unchanged. | Hosted CI and full PLRM I/O error semantics audit. |
| writehexstring | 1 | File / Stream | implemented | Writes each source byte as two uppercase hexadecimal digits without separators. | Hosted CI and full PLRM I/O error semantics audit. |

## Increment 1599 — token file form

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| token (file form) | 1 | File / Parsing | implemented | Reads one atomic or balanced composite object; pushes back atomic delimiter; returns token/true or false at EOF; consumes the file operand. | Hosted CI and full PLRM stream/error audit. |


## Increment 1600 — bytesavailable (CI pending)

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| bytesavailable | 1 | File / Stream | implemented | Returns a known immediate Len()/Buffered() count, includes pending pushback, and returns -1 after observed EOF or when the count is unknown. | Hosted CI and broader file error semantics audit. |

## Increment 3854 — graphics path curve operator

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| curveto | 1 | Graphics / Paths | implemented (native + flattened) | Accepts six finite numeric operands, requires a current point, transforms the cubic control/end points through the CTM, preserves a native cubic segment, and adaptively flattens points for raster painting; operand stack remains unchanged on failure. | Exact-HEAD validation; independent SVG/PDF parser and renderer checks. |

## Increment 3855 — adaptive `curveto` geometry

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| curveto | 1 | Graphics / Paths | implemented (native + adaptive flattening) | Uses recursive De Casteljau subdivision with 0.25 device-pixel flatness tolerance and a depth-12 safety cap; rejects non-finite subdivision calculations. | Full exact-HEAD validation and independent SVG/PDF parser and renderer checks. |


## Increment 3856 — native cubic vector serialization

| Backend | Status | Verified by source/tests | Remaining work |
| --- | --- | --- | --- |
| SVG | native cubic command implemented | graphics.PathSegmentCubic is serialized as SVG C; integration test checks that no flattened L commands replace the curve. | Run tests and validate output with an independent SVG renderer. |
| PDF | native cubic command implemented | graphics.PathSegmentCubic is serialized as PDF c; integration test checks the content stream. | Run tests and validate output with an independent PDF parser/renderer. |
| Raster | adaptive flattened geometry retained | Subpath.Points continues to contain flattened curve points used by fill/stroke rasterization. | Compare raster output against vector output on representative fixtures. |


## Increment 3868 — `eofill` implementation checkpoint

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `eofill` | 1 | Path / Painting | implemented | Registered in the VM; raster scan conversion uses even-odd crossing parity; SVG emits `fill-rule="evenodd"`; PDF emits `f*`. Regression cases cover same-direction nested contours and the transparent inner hole. | Execute the focused and full Go test suites on this revision; audit operand/error behavior and additional self-intersecting/overlapping contours before marking tested or conformant. |

This operator-level checkpoint does not change the aggregate Path / Painting domain row to conformant. The ordinary `fill` operator continues to use nonzero winding.


## Increment 3869 — `setlinecap` implementation checkpoint

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `setlinecap` | 1 | Graphics State | implemented | Accepts integer values 0 (butt), 1 (round), and 2 (square); persists through graphics-state save/restore; captured by paint operations; raster endpoint handling and SVG/PDF serialization are implemented. | Execute current graphics/VM/render tests; audit remaining PLRM raster edge semantics before marking tested or conformant. |

The aggregate Graphics State domain remains partial. This operator checkpoint does not imply support for line joins, dash patterns, miter limits, or all other graphics-state parameters.


## Increment 3870 — `setlinejoin` implementation checkpoint

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| `setlinejoin` | 1 | Graphics State | implemented | Accepts integer values 0 (miter), 1 (round), and 2 (bevel); persists through graphics-state save/restore; captured by paint operations; raster joins and SVG/PDF serialization are implemented. | Execute current graphics/VM/render tests; audit acute-angle and miter-limit edge cases before marking tested or conformant. |

The aggregate Graphics State domain remains partial. This operator checkpoint does not imply support for dash patterns, configurable miter limits, or all other graphics-state parameters.


## Increment 3871 — setdash implementation checkpoint

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
| --- | --- | --- | --- | --- | --- |
| setdash | 1 | Graphics State | implemented (partial semantics) | Stores pattern and phase; saves/restores state; validates array values; raster/SVG/PDF share CTM-aware user-space dash splitting; native cubic segments are split and preserved using numerical arc-length inversion. | Singular-CTM semantics; numerical arc-length error bounds; execute current runtime tests; complete PLRM error/limit semantics before tested/conformant. |

Normative behavior: Adobe PLRM3 describes an empty array as solid, nonempty arrays as nonnegative values with at least one nonzero entry, odd-length arrays as repeating cyclically, and phase as distance into the pattern applied independently to each subpath. Dash ends use line caps and corners within dashes use line joins. See [PLRM3 setdash](https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=681). The current raster path model uses device-space flattened points, so user-space dash scaling remains a known limitation.


## Image painting operators — Increment 3916

| Operator | Status | Implemented form | Known limitations |
|---|---|---|---|
| `image` | PARTIAL | Level 1 operand form: bounded string or execution-stack-scheduled procedure sources with 1/2/4/8/12-bit grayscale samples; Level 2 ImageType 1 dictionary form: 1/2/4/8/12-bit DeviceGray, DeviceRGB, DeviceCMYK, and active DeviceN samples; dictionary procedure chunks accumulate through bounded continuations | Procedure output must be readable strings; other source object types are rejected; only ImageType 1 is supported |
| `colorimage` | PARTIAL | Interleaved `multi=false` and planar three-source `multi=true` RGB, 1/2/4/8/12-bit string/procedure inputs; procedure chunks accumulate through bounded continuations; planar component scanlines are independently byte-aligned and repacked into interleaved RGB; 12-bit planar procedure-source success path verified on the current main revision, including unequal per-plane chunk partitions and row alignment | Other component layouts beyond three RGB planes are not supported |
| `imagemask` | PARTIAL | One-bit, byte-aligned string or execution-stack-scheduled procedure source; both polarity values; invocation-time fill-color snapshot; clipping and affine image matrix | Only one-bit mask sources are supported |


### PDF image transparency — Increment 3918

Transparent image resources are serialized as RGB image XObjects with an associated 8-bit DeviceGray soft-mask XObject referenced through `/SMask`. Opaque images omit the soft mask. Procedure-backed image data sources and broader PDF interoperability validation remain incomplete.


## Increment 3938 — `widthshow`

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
|---|---|---|---|---|---|
| `widthshow` | 1 | Text / Font | implemented | Adds a two-axis displacement after each occurrence of a selected byte code; preserves AFM glyph advances, CTM transformation, display-list glyph positions, final text position, and operand-stack atomicity on type/range errors. | Run focused and full tests on exact HEAD; complete PLRM error/encoding behavior and broader font support before tested/conformant. |

This is a bounded single-byte text-placement implementation, not complete PostScript string encoding or font conformance.


## Increment 3939 — `ashow` trailing displacement correction

| Operator | LanguageLevel | Domain | Status | Verified behavior | Remaining work |
|---|---|---|---|---|---|
| `ashow` | 1 | Text / Font | implemented (semantic correction) | Applies `(ax, ay)` after every character, including the final character; glyph origins and final text position are covered by graphics/VM regression cases. | Run focused and full tests on exact HEAD; complete broader font encoding and PLRM error behavior before tested/conformant. |

The preceding user-reported full-suite pass applies to Increment 3938, before this correction.


## Increment 4146 — rendering-oriented VM save/restore

- Registered `save` and `restore` so common PS/EPS prologs using VM save points can execute instead of failing with `undefined`.
- Added a dedicated `SaveKind` runtime object and `savetype` result from `type`.
- Save tokens are scoped to one execution context; restoring an older live token invalidates it and all newer tokens. Invalid, stale, foreign, or non-save operands return `invalidrestore` without consuming the operand.
- This is intentionally `PARTIAL`: token lifetime is modeled, but VM heap and dictionary rollback are not implemented. It is sufficient for rendering prologs that use save/restore as allocation guards and do not depend on rollback side effects; it is not a claim of full PLRM save semantics.
- Added VM regression tests for type, nested token invalidation, invalid operands, underflow, and stack overflow.
- Validation: code prepared against main head `fdee616a34dfce707eecb7bc17f71b682061cc67`; this GitHub editing session cannot execute Go tests or gofmt. Run `gofmt -w object/object.go vm/vm.go vm/operator.go vm/coverage_operators_test.go`, then `go test ./vm -run '^TestVMSaveRestoreOperators$' -count=1` and the reported Dore-tree regression before full `go test ./... -json -timeout=300s`.


## Increment 4966 — `awidthshow`

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
|---|---|---|---|---|---|
| `awidthshow` | 1 | Text / Font | implemented | Accepts `wx wy charcode ax ay string`; applies `(ax, ay)` after every byte, including the final byte, and additionally applies `(wx, wy)` after each selected byte. Both vectors are transformed by CTM; glyphs are serialized as independent positioned text operations. The VM validates operand types/range and consumes the six operands only after successful graphics execution. | Run focused graphics/VM and full tests on exact HEAD; audit all PLRM error/encoding semantics and broader font support before marking tested/conformant. |

This implementation is bounded to the engine's existing single-byte font encoding and supported Core 14 metrics; it is not full text shaping or arbitrary-font conformance.


## Increment 4967 — `glyphshow`

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
|---|---|---|---|---|---|
| `glyphshow` | 2 | Text / Font | implemented | Accepts a glyph name and renders that glyph independent of the active Encoding vector. The implementation routes the name through a temporary private one-byte encoding, restores the selected font unchanged, and retains the glyph identity in the recorded text operation. VM accepts name/literal-name operands and consumes only on success. | Run focused and full tests on exact HEAD; verify unsupported glyph behavior and backend-specific extraction for broader font sets. |

This implementation is bounded by the renderer's existing Core 14 metrics and raster/vector glyph repertoire; it does not add arbitrary font-program loading.


## Increment 4968 — `charpath`

| Operator | LanguageLevel | Domain | Status | Implemented behavior | Remaining work |
|---|---|---|---|---|---|
| `charpath` | 1 | Text / Path | partial | Accepts `string bool`, appends closed vector contours for supported glyphs in the current compact 5x7 raster repertoire, applies the current CTM and FontMatrix, and advances the text position using Core 14 AFM widths. VM validates both operands and consumes them only after successful path construction. | Native Type 1/Type 3 glyph outlines, full stroke-flag semantics, zero-advance mark outlines, and unsupported bitmap glyph faces remain unsupported. Run focused and full tests on exact HEAD. |

`charpath` contours are a vectorization of approximate bitmap cells; they must not be treated as source-font-quality outlines.
