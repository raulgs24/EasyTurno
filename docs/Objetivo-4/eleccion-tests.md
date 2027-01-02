# Elección de herramientas de test

Las opciones las he buscado en la sección Testing de [awesome-go](https://github.com/avelino/awesome-go#testing) y en [pkg.go.dev](https://pkg.go.dev).

## Biblioteca de aserciones

Es un conjunto de funciones que comparan lo que devuelve mi código con lo que esperaba, si esto no coincide, marca el test como fallido y me indica un mensaje de fallo

### Criterios
Un criterio que se tomará en cuenta será el tiempo que tarda go test con un mismo test escrito con cada opción. Se elegirá la biblioteca que tarde menos midiendola con hyperfine. Se considerará que dos opciones empatan cuando las medias se solapan teniendo en cuenta la desviación. Se elegirá también al que avise al compilar si comparo tipos distintos y compare mapas sin tener que escribir un if, esto es necesario porque, por ejemplo, Cuadrar devuelve mapas y casi todos mis tests lo comparan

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

Tenemos tres opciones a elegir, optaré por alecthomas/assert ya que así cada comprobación no necesita un if (en sin biblioteca sí necesita) y el assert de alecthomas/assert compara tipos en compilación, is lo hace en ejecución, haciendo que me diga exactamente donde falla y que tipos no encajan, en cambio con is, el error apareceria al lanzar el test.

## Framework
Es lo que organiza los tests, decide como se escriben, como se agrupan y que se ejecuta antes o después de cada uno.

### Criterio

Un criterio consiste en el **tiempo que tarda cada framework en ejecutar el mismo test**, buscando el Framework que tarde menos.
Es importante ya que los tests se van a ejecutar cada vez que se lance just test, cuanto menos tarde, más a menudo los puedo lanzar sin que estorben. También se tendrá en cuenta que no se quede bloqueado cuando falla un test y  que una regla no afecte a otra.

### Opciones
Para que sea objetivo, se lanzará el mismo test en todos con una copia del proyecto por Framework y con hyperfine (todas con alecthomas/assert, para que solo cambie el Framework).

Como opciones tendremos en cuenta [testing](https://pkg.go.dev/testing), [goblin](https://github.com/franela/goblin), [GoConvey](https://github.com/smartystreets/goconvey) y [Ginkgo](https://github.com/onsi/ginkgo).

Tras hacer la prueba con hyperfine se obtienen los siguientes resultados:
![Hyperfine de los tiempos del framework](../img/Objetivo-4/tiempos-framework.png)

Tras ver estos datos, se puede ver que testing (367,5 ± 31,1 ms) ,goblin (374,5 ± 28,0 ms) y GoConvey (387,5 ± 16,0 ms) empatan y Ginkgo (977,5 ± 59,2 ms) se queda fuera.

### Elección

Al hacer pruebas, si un test falla, con goblin se queda bloqueado 5 segundos, al haber elegido la biblioteca alecthomas/assert, por lo que elijo entre GoConvey y testing.

Estas son equivalentes en tiempo, los diferencian unos milisegundos que no se notan al trabajar, con testing, lo que se prepara fuera lo comparten todas las reglas, en cambio GoConvey repite la preparación antes de cada regla, por lo que elijo GoConvey.

![Hyperfine con test fallido](../img/Objetivo-4/framework-test-fail.png)

## Herramienta de test

Es el programa que se ejecuta desde la terminal para que los tests se pongan en marcha, busca los tests del proyecto, los compila, lo ejecuta e informa del resultado.

### Criterio
Al igual que en el resto de secciones, comprobaremos lo que tarda cada herramienta en lanzar todos los tests del proyecto y se optará por la que tenga un tiempo menor.
También se optará por la que me deje lanzar solo el test de una regla, ya que cuando cambio una regla o falla, solo quiero probar esa.

### Opciones
Como opciones tenemos [go test](https://pkg.go.dev/cmd/go#hdr-Test_packages) y [ginkgo](https://github.com/onsi/ginkgo)


![Hyperfine con los tiempos de las herramientas](../img/Objetivo-4/tiempos-herrramientas.png)

### Elección
Se puede observar como ginkgo y go test empatan en tiempo (272,6 ± 34,8 ms y 264,7 ± 29,4 ms) así que elijo go test porque me permite lanzar solo un test, Ginkgo también lo permite pero únicamente en tests escritos en Ginkgo, por lo que no me sirve.