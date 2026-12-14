# Elección de herramientas de test

Las opciones las he buscado en la sección Testing de [awesome-go](https://github.com/avelino/awesome-go#testing) y en [pkg.go.dev](https://pkg.go.dev).

## Biblioteca de aserciones

Es un conjunto de funciones que comparan lo que devuelve mi código con lo que esperaba, si esto no coincide, marca el test como fallido y me indica un mensaje de fallo

### Criterios
Los campos de mi modelo son privados para que solo los toque la entidad, y no se van a hacer publicos para testearlos, por lo que necesito que **la biblioteca pueda comparar mis fallos con campos privados sin configurar nada**. (1)
Tambien se tendrá en cuenta el **mensaje de fallo** (2) , el cual si señala el fallo y el campo distinto, cumpliría este criterio, a su vez, no se cumpliria si muestra listas enteras o yo tengo que buscar la diferencia.
Si siguen empatadas después de este segundo criterio se utilizará **la que tarde menos** (con hyperfine).

### Opciones

Todo se ha probado en una copia del repo, el mismo test, roto a propósito, con todas las bibliotecas.

- **Sin biblioteca** (if + t.Errorf): Cumple el primer criterio, pero no el segundo, ya que muestra dos listas completas y sin marcar la diferencia.
![Resultado del test sin biblioteca](../img/Objetivo-4/test-sin-biblioteca.png)
- **[testify](https://github.com/stretchr/testify) v1.12.1**: Cumple los dos criterios principales ya que compara los campos privados sin problema y me muestra las diferencias con un expected y un actual
![Resultado del test con testify](../img/Objetivo-4/test-testify.png)
- **[gotest.tools](https://github.com/gotestyourself/gotest.tools) v3.5.2**: No cumple el criterio 1.
![Resultado del test con gotest.tools](../img/Objetivo-4/test-gotesttools.png)
- **[Gomega](https://github.com/onsi/gomega) v1.44.0**: Cumple el criterio 1 ya que compara campos privados sin problema pero no cumple el criterio 2, ya que no marca donde está la diferencia
![Resultado del test con Gomega](../img/Objetivo-4/test-gomega.png)
- **[matryer/is](https://github.com/matryer/is) v1.4.1**: Cumple el criterio 1 ya que compara sin problema campos privados, pero no cumple el criterio 2, imprime dos listas separadas y no marca nada, lo que hace que tenga que comparar a mano que cambia el puesto, no salen nombres de campo, así que no sé que es cada valor y el día sale como número.
![Resultado del test con matryer/is](../img/Objetivo-4/test-is.png)
- **[alecthomas/assert](https://github.com/alecthomas/assert) v2.11.0**: Cumple el criterio 1 ya que compara campos privados sin previas configuraciones y también cumple el criterio 2 ya que el mensaje solo muestra la parte que cambia y la marca.
![Resultado del test con alecthomas/assert](../img/Objetivo-4/test-alecthomas.png)


alecthomas/assert y testify cumple ambos criterios, por tanto hay que emplear el criterio de desempate por tiempo con hyperfine, el cual ha dado el siguiente resultado
![Hyperfine con testify y alecthomas/assert](../img/Objetivo-4/desempate.png)

### Elección

Por tanto, tras evaluar los tres criterios anteriores, he decidido optar por alecthomas/assert ya que cumple los 2 criterios principales y desempata con testify con el criterio de desempate.

## Framework
Es lo que organiza los tests, decide como se escriben, como se agrupan y que se ejecuta antes o después de cada uno.

### Criterio

El criterio principal consiste en el **tiempo que tarda cada framework en ejecutar el mismo test**, buscando el Framework que tarde menos.
Es importante ya que los tests se van a ejecutar cada vez que se lance just test, cuanto menos tarde, más a menudo los puedo lanzar sin que estorben.

Si empatan, optaré por el que me especifique concretamente en que caso ha fallado.

### Opciones
Para que sea objetivo, se lanzará el mismo test en todos con una copia del proyecto por Framework y con hyperfine (todas con alecthomas/assert, para que solo cambie el Framework).

Como opciones tendremos en cuenta testing, goblin, GoConvey y Ginkgo.

Tras hacer la prueba con hyperfine se obtienen los siguientes resultados:
![Hyperfine de los tiempos del framework](../img/Objetivo-4/tiempos-framework.png)

Tras ver estos datos, se puede ver que testing, goblin y GoConvey prácticamente empatan así que toca aplicar el criterio de desempate.

### Elección

Tras aplicar el criterio de desempate, opto por testing ya que es el único de los empatados que me dice que caso ha fallado

## Herramienta de test

Es el programa que se ejecuta desde la terminal para que los tests se pongan en marcha, busca los tests del proyecto, los compila, lo ejecuta e informa del resultado.

### Requisito

Las herramientas **deben funcionar sin permiso de escritura en los fuentes**, al lanzar los tests, la herramienta no puede modificar ni crear ficheros dentro del proyecto, lo considero requisito y no criterio puesto que no elijo entre las opciones según lo bien que lo hagan, esto se cumple o no. Es necesario para el Objetivo 5.

Vamos a comprobar este requisito con las dos herramientas que tomamos en cuenta, ginkgo y go test.

![Requisito de herramientas de test](../img/Objetivo-4/comprobacion-requisito.png)

Se puede ver que Ginkgo no lo cumple, por lo que solo nos quedamos go test. Existen más herramientas, pero utilizan como base go test, por lo que también quedan descartadas ya que no son alternativas.

### Elección
Tras la criba del requisito, solo nos quedamos con una opción, go test.

## Principios F.I.R.S.T.

- **Fast:** los tests no leen ficheros ni usan la red; trabajan solo con estructuras en memoria. El paquete entero se ejecuta en milisegundos.
- **Independent:** cada subtest crea su propio cuadrante, su demanda y sus trabajadores. No hay estado compartido entre tests ni importa el orden en que se ejecutan; lo único común son turnos, que son valores que no cambian.
- **Repeatable:** no se usa la hora actual ni nada aleatorio. Los map de Go no tienen orden, así que los turnos, los puestos y los trabajadores se recorren siempre en el mismo. 
- **Self-validating:** cada test termina en una aserción de alecthomas/assert y pasa o falla sin tener que mirar la salida. Los tests no tienen if ni for, así que su complejidad ciclomática es 1.
- **Timely:** cada test se escribió antes que su código. Primero fallaba porque la función no existía, y después se escribió el código hasta que pasó. Cada issue de las reglas del cuadrante se resuelve con el commit que incluye su test.