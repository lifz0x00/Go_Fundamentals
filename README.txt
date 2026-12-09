Contents
🟥 Variable Declaration
🟥 Multiple Variable Declaration 
🟥 Data Types (Basic Types)
🟥 Data Types (Aggregate Types)
🟥 Data Types (Reference Types)
🟥 Data Types (Interface Types)
🟥 Zero Values
🟥 fmt.Printf Formatting
🟥 Operators
---

🟥 Variable Declaration
---
var <var_name> <Types>
var <var_name> <Types> = <value>
<var_name> := <value>
_ = <value> // blackhole variable
<var_name> := new(Types)

🟥 Multiple Variable Declaration
---
var <var_name1>, <var_name2>, <var_name3> <Types>
var <var_name1>, <var_name2>, <var_name3> = <value1>, <value2>, <value3>
<var_name1>, <var_name2>, <var_name3> := <value1>, <value2>, <value3>

🟥 Data Types (Basic Types)
---
Integer (Signed) 🟧
int -> Computer Architecture: 32bit(int32) or 64bit(int64) 
int8 -> -128 ~ 127 (8-bit)
int16 -> -32,768 ~ 32,767 (16-bit)
int32 -> -2,147,483,648 ~ 2,147,483,647 (32-bit)
int64 -> -9,223,372,036,854,775,808 ~ 9,223,372,036,854,775,807 (64-bit)

Integer (Unsigned) 🟧
uint -> Computer Architecture: 32bit(int32) or 64bit(int64) 
uint8 -> 0 ~ 255 (8-bit)
uint16 -> 0 ~ 65,535 (16-bit)
uint32 -> 0 ~ 4,294,967,295 (32-bit)
uint64 -> 0 ~ 18,446,744,073,709,551,615 (64-bit)
uintptr -> Large enough to hold all the pointer address bits (32/64-bit)

Alias Integer 🟧
byte -> 0 ~ 255 (alias uint8) -> Data biner mentah atau karakter ASCII -> 'A', 65
rune -> -2,147,483,648 ~ 2,147,483,647 (alias int32) -> Satu titik kode karakter Unicode -> '🚀', '中', 128640

Floating-Point 🟧
float32 -> ±1,18 × 10⁻³⁸ ~ ±3,4 × 10³⁸ (precision ~6–7 digit) -> 3.14, -0.5
float64 -> ±2,23 × 10⁻³⁰⁸ ~ ±1,8 × 10³⁰⁸ (precision ~15–17 digit) -> 3.14159265359

Complex 🟧
complex64 -> Real and imaginary parts, each within the float32 range -> 1 + 2i
complex128 -> Real and imaginary parts, each within the float64 range -> 3.5 - 4.2i

Boolean 🟧
bool -> true or false (1 byte) -> true, falsae

String 🟧
string -> Dynamic length (limited by system memory capacity) -> Kumpulan byte UTF-8 (immutable) -> "Hello, world!"

🟥 Data Types (Aggregate Types)
---
Array -> Panjang tetap (fixed), ditentukan saat kompilasi ([N]T)
Struct -> Jumlah field fleksibel sesuai definisi tipe

🟥 Data Types (Reference Types)
---
Slice -> Panjang & kapasitas dinamis (berkembang sesuai kebutuhan) -> Potongan (view) dari array di belakangnya
Map -> Pasangan key-value dinamis (dibatasi memori) -> Koleksi data berbasis kunci unik tidak berurutan -> []string{"Red", "Blue"} 
Pointer -> Alamat memori valid (32-bit atau 64-bit) atau nil -> Penunjuk langsung ke lokasi memori variabel lain -> &number (0xc0000a6010)
Channel -> Kapasitas buffer 0 (unbuffered) hingga N (buffered) -> Jalur komunikasi data antar-Goroutine -> make(chan int, 5) 
Function -> Tanda tangan (signature) parameter & return spesifik -> Fungsi yang diperlakukan sebagai nilai variabel -> func(a int) int { return a * 2 }

🟥 Data Types (Interface Types)
---
Interface -> Semua tipe yang mengimplementasikan kontrak method-nya -> var r io.Reader = os.Stdin
Any -> Semua tipe data di Go tanpa terkecuali (alias interface{}) -> var bebas any = 42

🟥 Zero Values
---
int, int8–int64, uint, uint8–uint64, uintptr, byte, rune -> 0
float32, float64, complex64, complex128 -> 0 / 0+0i
bool -> false
string -> ""
pointer, slice, map, channel, func, interface, any -> nil

🟥 fmt.Printf Formatting
Reference: https://yourbasic.org/golang/fmt-printf-reference-cheat-sheet
---
Integer (indent, base, sign) 🟧
Value: 15
%b  -> Base 2 (Binary) -> 1111
%o  -> Base 8 (Octal) -> 17
%d  -> Base 10 (Decimal) -> 
%x  -> Base 16 (Hexadecimal), lower_case -> f
%X  -> Base 16 (Hexadecimal), upper_case -> F 
%#x -> Base 16 (Hexadecimal), with leading 0x -> 0xf 

Default formats and type 🟧
Value: User{Name: "LIFZ", Age: 26}
%v  -> Default format -> {LIFZ 26}
%+v -> Detail Field Struct -> {Name:LIFZ Age:26}
%#v -> Go-syntax representation -> main.User{Name:"LIFZ", Age:26}
%T  -> The type of the value -> main.User

Character (quoted, Unicode) 🟧
Value 1: 65 (Unicode letter A)
%c  -> Character -> A
%q  -> Quoted character -> 'A'
%U  -> Unicode -> U+0041
%#U -> Unicode with character -> U+0041 'A'

Boolean (true/false) 🟧
%t -> bool -> true/false

Pointer (hex) 🟧
%p -> pointer -> 0xc0000140a0

Float (indent, precision, scientific notation) 🟧
Value: 123.456
%e    -> Scientific notation -> 1.234560e+02
%f    -> Decimal point, no exponent -> 123.456000
%.2f  -> Default width, precision 2 -> 123.46
%8.2f -> Width 8, precision 2 -> ␣␣123.46
%g    -> Exponent as needed, necessary digits only -> 123.456

String or byte slice (quote, indent, hex) 🟧
Value: "café"
%s   -> Plain string -> café
%6s  -> Width 6, right justify -> ␣␣café
%-6s -> Width 6, left justify -> café␣␣
%q   -> Quoted string -> "café"
%x   -> Hex dump of byte values -> 636166c3a9
% x  -> Hex dump with spaces -> 63 61 66 c3 a9

Special values 🟧
\a -> U+0007 alert or bell
\b -> U+0008 backspace
\\ -> U+005c backslash
\t -> U+0009 horizontal tab
\n -> U+000A line feed or newline
\f -> U+000C form feed
\r -> U+000D carriage return
\v -> U+000b vertical tab

🟥 Operators
---
Arithmetic 🟧
Symbol // Description // Example
+ // Addition / string concatenation // 5 + 2 = [7]
- // Subtraction // 5 - 2 = [3]
* // Multiplication // 5 * 2 = [10]
/ // Division // 5 / 2 = [2]
% // Modulus (remainder) // 5 % 2 = [1]
++ // Increment by 1 (postfix only)	// x++
-- // Decrement by 1 (postfix only)	// x--

Comparison 🟧
Symbol -- Description -- Example
== 	-- Equal to -- x == y
!= 	-- Not equal to -- x != y
> 	-- Greater than -- x > y
< 	-- Less than -- x < y
>= 	-- Greater than or equal to -- x >= y
<= 	-- Less than or equal to -- x <= y

Logical 🟧
Symbol -- Description -- Example
&& -- Logical AND (true if both are true) -- x && y
|| -- Logical OR (true if either is true) -- x || y
!  -- Logical NOT (inverts boolean value) -- !x

Assignment 🟧
Symbol -- Description -- Example
= -- Assign value to an existing variable -- x = 10
:= -- Short variable declaration and assignment -- x := 10
+=, -=, *=, /=, %= -- Compound arithmetic assignment -- x += 5 (x = x + 5)

Bitwise 🟧
Symbol -- Description -- Example
&, |, ^	-- Bitwise AND, OR, and XOR	a & b
&^ -- Bit clear (AND NOT) -- x &^ y
<< -- Left shift -- x << 1
>> -- Right shift bits -- x >> 1

Pointer & Channel 🟧
Symbol -- Description -- Example
& -- Address-of (get memory address) -- ptr := &x
* -- Dereference (read/write pointer value) -- *ptr = 20
<- -- Send to or receive from a channel	 -- ch <- 1 / <-ch