Contents
---
🟩 Compilation
🟥 Variable Declaration
🟥 Constant Declaration
🟥 Data Types (Basic Types)
Integer (Signed) 🟨
Integer (Unsigned) 🟨
Alias Integer 🟨
Floating-Point 🟨
Complex 🟨
Boolean 🟨
String 🟨
🟥 Type Conversion
Explicit 🟨
Implicit 🟨
🟥 Operators
Arithmetic 🟨
Comparison 🟨
Logical 🟨
Assignment 🟨
Bitwise 🟨
Pointer & Channel 🟨
🟥 Operators Precedence
🟥 Data Types (Aggregate Types)
🟥 Data Types (Reference Types)
🟥 Data Types (Interface Types)
🟥 Data Types (Zero Values)
🟥 List Print Formatting
🟥 fmt.Printf Formatting
Integer (indent, base, sign) 🟨
Default formats and type 🟨
Character (quoted, Unicode) 🟨
Boolean (true/false) 🟨
Pointer (hex) 🟨
Float (indent, precision, scientific notation) 🟨
String or byte slice (quote, indent, hex) 🟨
Special values 🟨
---

🟩 Compilation
---
$ go build
Mengompilasi kode (.go) menjadi file biner (executable) yang siap dijalankan langsung oleh sistem operasi tanpa memerlukan runtime tambahan.

$ go run
Mengompilasi kode ke dalam folder sementara (temporary directory), langsung mengeksekusinya, lalu menghapus file binernya setelah program selesai. Cocok untuk tahap development.

$ go install
Mengompilasi paket dan memindahkan file binernya ke direktori $GOPATH/bin (biasanya ~/go/bin), sehingga program bisa dipanggil dari direktori mana saja di terminal seperti perintah CLI biasa.

List Flag:
-race --> Mengaktifkan detektor race condition pada kode konkuren --> go build -race
-tags --> Memilih file dengan build tag tertentu (misal mode dev/prod) --> go build -tags=dev
-a --> Memaksa kompilasi ulang semua dependensi meski sudah di-cache --> go build -a
-v --> Menampilkan nama paket yang sedang dikompilasi (verbose) --> go build -v
-trimpath --> Menghapus path direktori lokal dari file biner demi keamanan --> go build -trimpath

🟥 Variable Declaration
---
var <name> T # Declaration Without Initial Value / Zero Value
var <name> T = <x> # Complete Declaration with Data Types and Value
<name> = <x> # Declaration with Type Inference
<name> := <x> # Short Variable Declaration
_ = <x> # Blackhole Variable
<name> := new(T) # Declaration with Keyword 'new' 
# Multiple Declaration (Grouping)
var (
    <name> T = <x>
    <name> T = <x>
    <name> T = <x>
)
# Multiple Declaration Without Initial Value / Zero Value
var <name1>, <name2>, <name3> T 
# Multiple Declaration with Type Inference
var <name1>, <name2>, <name3> = <x1>, <x2>, <x3> 
# Short Multiple Variable Declaration
<name1>, <name2>, <name3> := <x1>, <x2>, <x3> 

🟥 Constant Declaration
---
const <name> T #  Declaration with explicit mode
const <name> = <x> # Declaration with implicit mode
# Multiple Declaration (Grouping)
const (
    <name> = <x>
    <name> = <x>
    <name> = <x>
)
# Sample special identification const with iota
const (
	Minggu = iota // 0
	Senin         // 1
	Selasa        // 2
	Rabu          // 3
	Kamis         // 4
	Jumat         // 5
	Sabtu         // 6
)

🟥 Type Conversion
---
Explicit 🟨
var numInt int = 42
var numFloat float64 = float64(numInt) // int to float64 (42.0)

Conversion rules:
1. Safe Conversion Direction (Small to Large / Widening)
int8 -> int16 -> int32 -> int64
uint8 (byte) -> uint16 -> uint32 -> uint64
float32 -> float64
int -> float64

2. Risky Conversion Direction (Large to Small / Narrowing)
float64 -> int
int64 -> int8
int -> uint

3. Specialized Conversion Flows (Strings and Interfaces)
string <-> strconv <-> int / float64 / bool
string <-> []byte / rune
any / interface{}

Implicit 🟨
No, implicit (automatic) data type conversion is not supported in Go due to its strict type system; therefore, any conversion between data types must be written explicitly.

🟥 Data Types (Basic Types)
---
Integer (Signed) 🟨
int   -> Follows computer architecture 32-bit(int32) / 64-bit(int64) 
int8  -> 1 byte (8-bit)  -> -128 ~ 127 
int16 -> 2 byte (16-bit) -> -32,768 ~ 32,767 
int32 -> 4 byte (32-bit) -> -2,147,483,648 ~ 2,147,483,647 
int64 -> 8 byte (64-bit) -> -9,223,372,036,854,775,808 ~ 9,223,372,036,854,775,807

Integer (Unsigned) 🟨
uint    -> Follows computer architecture 32-bit(int32) / 64-bit(int64) 
uint8   -> 1 byte (8-bit)         -> 0 ~ 255 
uint16  -> 2 byte (16-bit)        -> 0 ~ 65,535 
uint32  -> 4 byte (32-bit)        -> 0 ~ 4,294,967,295 
uint64  -> 8 byte (64-bit)        -> 0 ~ 18,446,744,073,709,551,615 
uintptr -> 4 / 8 byte (32/64-bit) -> Follows the OS pointer size (0 up to the OS memory address)

Alias Integer 🟨
byte ->  1 byte (8-bit) alias uint8  -> 0 ~ 255
rune ->  4 byte (32-bit) alias int32 -> -2,147,483,648 ~ 2,147,483,647

Floating-Point 🟨
float32 -> 4 byte (32-bit) -> ±1,18 × 10⁻³⁸ ~ ±3,4 × 10³⁸ (precision ~6–7 digit)
float64 -> 8 byte (64-bit) -> ±2,23 × 10⁻³⁰⁸ ~ ±1,8 × 10³⁰⁸ (precision ~15–17 digit)

Complex 🟨
complex64  -> 8 byte (64-bit)   -> Real and imaginary parts, each within the float32 range
complex128 -> 16 byte (128-bit) -> Real and imaginary parts, each within the float64 range

Boolean 🟨
bool -> true or false (1byte (8-bit)) -> true, false

String 🟨
string -> 16 byte (header) + text content -> A collection of UTF-8 bytes; the maximum length is limited by memory (RAM) capacity and the system's `int` size.

🟥 Data Types (Aggregate Types)
---
Array -> A collection of elements of the same type with a fixed length that cannot be changed after declaration. -> [3]string
Struct -> A collection of fields (properties) that can have different data types, forming an object structure. -> struct { ID int; Nama string }

🟥 Data Types (Reference Types)
---
Slice -> A dynamic slice that references an array; its size is flexible and can be increased. -> []int
Map -> An unordered key-value pair data structure (dictionary) for fast lookups -> []string{"Red", "Blue"} 
Pointer -> Storing the memory address directly from a variable -> &number (0xc0000a6010)
Channel -> A communication channel for sending and receiving data securely between goroutines in concurrent programming. -> chan bool
Function -> A data type that represents a function signature, allowing a function to be stored in a variable or passed as an argument. -> func(int, int) int

🟥 Data Types (Interface Types)
---
Interface -> An abstract type that can hold a value of any concrete data type, provided that the type implements all the required methods.
Empty Interface (any / interface{}) -> An interface with no methods, capable of holding values ​​of any data type that exists in Go.

🟥 Data Types (Zero Values)
---
int, int8 ~ int64 -> 0
uint, uint8 ~ uint64, uintptr -> 0
byte, rune -> 0
float32, float64 -> 0 (0.0)
complex64, complex128 -> 0+0i
byte (alias uint8) -> 0
ruen (alias int32) -> 0
bool -> false
string -> ""
pointer, slice, map, channel, func, interface, any -> nil

🟥 List Print Formatting
---
fmt.Print():
1. Tidak ada baris baru otomatis (\n)
2. Spasi Antar Argumen: Hanya jika kedua argumen bukan string
3. Tidak Mendukung Format (%s, %d, dll.)

fmt.Println():
1. Spasi Antar Argumen: Hanya jika kedua argumen bukan string
2. Spasi Antar Argumen: Ya (selalu ditambah spasi)
3. Tidak Mendukung Format (%s, %d, dll.)

fmt.Printf():
1. Tidak ada baris baru otomatis (harus tulis \n manual)
2. Spasi Antar Argumen: Tidak otomatis (mengikuti format string)
3. Mendukung Format (%s, %d, dll.) -> 

🟥 fmt.Printf Formatting
Reference: https://yourbasic.org/golang/fmt-printf-reference-cheat-sheet
---
Integer (indent, base, sign) 🟨
Value: 15
%b  -> Base 2 (Binary) -> 1111
%o  -> Base 8 (Octal) -> 17
%d  -> Base 10 (Decimal) -> 
%x  -> Base 16 (Hexadecimal), lower_case -> f
%X  -> Base 16 (Hexadecimal), upper_case -> F 
%#x -> Base 16 (Hexadecimal), with leading 0x -> 0xf 

Default formats and type 🟨
Value: User{Name: "LIFZ", Age: 26}
%v  -> Default format -> {LIFZ 26}
%+v -> Detail Field Struct -> {Name:LIFZ Age:26}
%#v -> Go-syntax representation -> main.User{Name:"LIFZ", Age:26}
%T  -> The type of the value -> main.User

Character (quoted, Unicode) 🟨
Value 1: 65 (Unicode letter A)
%c  -> Character -> A
%q  -> Quoted character -> 'A'
%U  -> Unicode -> U+0041
%#U -> Unicode with character -> U+0041 'A'

Boolean (true/false) 🟨
%t -> bool -> true/false

Pointer (hex) 🟨
%p -> pointer -> 0xc0000140a0

Float (indent, precision, scientific notation) 🟨
Value: 123.456
%e    -> Scientific notation -> 1.234560e+02
%f    -> Decimal point, no exponent -> 123.456000
%.2f  -> Default width, precision 2 -> 123.46
%8.2f -> Width 8, precision 2 -> ␣␣123.46
%g    -> Exponent as needed, necessary digits only -> 123.456

String or byte slice (quote, indent, hex) 🟨
Value: "café"
%s   -> Plain string -> café
%6s  -> Width 6, right justify -> ␣␣café
%-6s -> Width 6, left justify -> café␣␣
%q   -> Quoted string -> "café"
%x   -> Hex dump of byte values -> 636166c3a9
% x  -> Hex dump with spaces -> 63 61 66 c3 a9

Special values 🟨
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
Arithmetic 🟨
+ // Addition or string concatenation // 5 + 2 = 7
- // Subtraction // 5 - 2 = 3
* // Multiplication // 5 * 2 = 10
/ // Division // 5 / 2 = 2
% // Modulus (remainder) // 5 % 2 = 1
++ // Increment by 1 (postfix only)	// x++ OR x += 1 OR x = x + 1
-- // Decrement by 1 (postfix only)	// x-- OR x -= 1 OR x = x - 1

Comparison 🟨
== 	-> Equal to                 -> x == y
!= 	-> Not equal to             -> x != y
> 	-> Greater than             -> x > y
< 	-> Less than                -> x < y
>= 	-> Greater than or equal to -> x >= y
<= 	-> Less than or equal to    -> x <= y

Logical 🟨
&& -> Logical AND -> x && y = false 
|| -> Logical OR  -> x || y = true
!  -> Logical NOT -> !x = false

Assignment 🟨
=                         -> Assign value to an existing variable -> x = 10
:=                        -> Short variable declaration and assignment -> x := 10
+=, -=, *=, /=, %=        -> Compound arithmetic assignment -> x += 5 (x = x + 5)
&=, |=, ^=, &^=, <<=, >>= -> Compound bitwise assignment -> x &= 5 (x = x & 5)

Bitwise 🟨
&  -> Bitwise AND         -> a & b
|  -> Bitwise OR          -> a | b
^  -> Bitwise XOR         -> a ^ b
&^ -> Bit Clear (AND NOT) -> a &^ b
<< -> Left shift          -> a << 2
>> -> Right shift         -> a >> 2

Pointer & Channel 🟨
&    -> Address-of             -> ptr := &x
*    -> Dereference            -> *ptr = 20
(<-) -> Channel Send / Receive -> ch <- 1 / <-ch

🟥 Operators Precedence
---
1. Priority 5 (Top): *, /, %, <<, >>, &, &^
2. Priority 4: +, -, |, ^
3. Priority 3: ==, !=, <, <=, >, >=
4. Priority 2: &&
5. Priority 1 (Bottom): ||