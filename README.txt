Variable Declaration
---
var <variable-name> <data-type>
var <variable-name> <data-type> = <value>
<variable-name> := <value>
_ = <value>
<variable_name> := new(data-type)

fmt.Printf Formatting
Reference: https://yourbasic.org/golang/fmt-printf-reference-cheat-sheet
---
Integer (indent, base, sign)
Value: 15
%b  -> Base 2 (Binary)
%o  -> Base 8 (Octal)
%d  -> Base 10 (Decimal)
%#x -> Base 16 (Hexadecimal), with leading 0x
%x  -> Base 16 (Hexadecimal), lower_case
%X  -> Base 16 (Hexadecimal), upper_case

Character (quoted, Unicode)
Value 1: 65 (Unicode letter A)
%c  -> Character -> 
%q  -> Quoted character ->
%U  -> Unicode ->
%#U -> Unicode with character ->

Boolean (true/false)
%t -> bool -> true/false

Pointer (hex):
%p -> pointer

Float (indent, precision, scientific notation)
Value: 123.456
%e    -> Scientific notation
%f    -> Decimal point, no exponent
%.2f  -> Default width, precision 2
%8.2f -> Width 8, precision 2
%g    -> Exponent as needed, necessary digits only

String or byte slice (quote, indent, hex)
Value: "café"


Default formats and type
Value: []int64{0, 1}
%v  -> %s
%#v -> %6s
%T  -> %-6s
%q  -> 
%x  -> 
% x -> 

Special values
\a -> U+0007 alert or bell
\b -> U+0008 backspace
\\ -> U+005c backslash
\t -> U+0009 horizontal tab
\n -> U+000A line feed or newline
\f -> U+000C form feed
\r -> U+000D carriage return
\v -> U+000b vertical tab

Operators
---
Arithmetic
Simbol -- Penjelasan
+ -- penjumlahan
- -- pengurangan
* -- perkalian
/ -- pembagian
% -- modulus / sisa hasil pembagian

Comparison
Simbol -- Penjelasan
== 	-- apakah nilai kiri sama dengan nilai kanan
!= 	-- apakah nilai kiri tidak sama dengan nilai kanan
< 	-- apakah nilai kiri lebih kecil daripada nilai kanan
<= 	-- apakah nilai kiri lebih kecil atau sama dengan nilai kanan
> 	-- apakah nilai kiri lebih besar dari nilai kanan
>= 	-- apakah nilai kiri lebih besar atau sama dengan nilai kanan

Logical
Simbol -- Penjelasan
&& 	kiri dan kanan
|| 	kiri atau kanan
! 	negasi / nilai kebalikan

Bitwise
