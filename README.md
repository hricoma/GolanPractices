¿Cómo se declaran variables simples en Go?

Declarar variables en Go es sencillo. Para comenzar con lo básico:

Usa la palabra clave var seguida del nombre de tu variable.
Asigna un valor para que Go identifique automáticamente el tipo.
Un ejemplo claro sería:

var cadena = "inicial"

¿Cuáles son los tipos de datos básicos?

Los tipos de datos más sencillos que Go identifica automáticamente y que se pueden declarar directamente son:

String (cadena): datos textuales.
Int (enteros): números enteros.
Bool (booleanos): verdadero (true) o falso (false).

var enteroUno, enteroDos int = 10, 20
var booleano = true

¿Cómo declarar múltiples variables a la vez?

Go permite declarar varias variables en una sola línea, asignando valores simultáneamente:


var enteroUno, enteroDos int = 10, 20