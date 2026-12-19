# Elección de herramientas de test

Las opciones las he buscado en la sección Testing de [awesome-go](https://github.com/avelino/awesome-go#testing) y en [pkg.go.dev](https://pkg.go.dev).

## Biblioteca de aserciones

Es un conjunto de funciones que comparan lo que devuelve mi código con lo que esperaba, si esto no coincide, marca el test como fallido y me indica un mensaje de fallo

### Criterios
El criterio principal que se tomará en cuenta será el tiempo que tarda go test con un mismo test escrito con cada opción. Se elegirá la biblioteca que tarde menos midiendola con hyperfine. Se considerará que dos opciones empatan cuando las medias se solapan teniendo en cuenta la desviación.

### Opciones

Todo se ha probado en una copia del repo, con el mismo test.

Los resultados de Hyperfine son los siguientes:
![Tiempo medio de cada biblioteca de aserciones](../img/Objetivo-4/tiempo-bibliotecas.png)

- **Sin biblioteca**: Nos da de tiempo medio 253,0 ± 20,1 ms, haciéndo que no utilizar una biblioteca sea una opción a considerar.
- **[testify](https://github.com/stretchr/testify) v1.12.1**: Tarda 413,9 ± 23,4 ms de media, queda fuera por tiempo en comparación a otras opciones
- **[gotest.tools](https://github.com/gotestyourself/gotest.tools) v3.5.2**: Tarda 329,9 ± 22,1 ms de media, quedándose fuera al ser más lenta que otras opciones
- **[Gomega](https://github.com/onsi/gomega) v1.44.0**: Tarda 424,6 ± 30,1 ms quedándose fuera por ser más lenta.
- **[matryer/is](https://github.com/matryer/is) v1.4.1**: Tarda 260,9 ± 18,6 ms de media haciendo que sea una opción a considerar ya que empata con el tiempo de la opción sin biblioteca
- **[alecthomas/assert](https://github.com/alecthomas/assert) v2.11.0**: Tarda 266,5 ± 18,3 ms, haciendo que empate con la opción sin biblioteca e is.

Tenemos empatadas la opción sin biblioteca, la biblioteca is y la biblioteca alecthomas/assert


### Elección

Tenemos tres opciones a elegir, optaré por alecthomas/assert ya que así cada comprobación no necesita un if (descarto la opción sin biblioteca) y el assert de alecthomas/assert compara tipos en compilación, is lo hace en ejecución (descarto is), haciendo que me diga exactamente donde falla y que tipos no encajan, en cambio con is, el error apareceria al lanzar el test.

## Framework
Es lo que organiza los tests, decide como se escriben, como se agrupan y que se ejecuta antes o después de cada uno.

### Criterio

El criterio principal consiste en el **tiempo que tarda cada framework en ejecutar el mismo test**, buscando el Framework que tarde menos.
Es importante ya que los tests se van a ejecutar cada vez que se lance just test, cuanto menos tarde, más a menudo los puedo lanzar sin que estorben.

### Opciones
Para que sea objetivo, se lanzará el mismo test en todos con una copia del proyecto por Framework y con hyperfine (todas con alecthomas/assert, para que solo cambie el Framework).

Como opciones tendremos en cuenta [testing](https://pkg.go.dev/testing), [goblin](https://github.com/franela/goblin), [GoConvey](https://github.com/smartystreets/goconvey) y [Ginkgo](https://github.com/onsi/ginkgo).

Tras hacer la prueba con hyperfine se obtienen los siguientes resultados:
![Hyperfine de los tiempos del framework](../img/Objetivo-4/tiempos-framework.png)

Tras ver estos datos, se puede ver que testing (121,3 ± 4,2 ms) ,goblin (122,0 ± 6,8 ms) y GoConvey (133,2 ± 10,8 ms) empatan y Ginkgo (301,7 ± 5,6 ms) se queda fuera.

### Elección

Optaré por elegir testing, ya que sigue el estándar de Go (goblin y GoConvey añaden su propia forma para escribir tests) y funciona directamente con alecthomas/assert.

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
