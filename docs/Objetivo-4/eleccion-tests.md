# Elección de herramientas de test

Ningún issue de la HU001 se cierra sin un test que lo compruebe. Para eso necesito:

* **Escribir comprobaciones:** que comparen lo que devuelve el código con lo esperado; muchas veces, listas de fallos del cuadrante.
* **Agrupar los casos de cada issue:** preparar sus datos (plantilla y cuadrante) en cada test.
* **Ejecutarlos con una sola orden:** igual en mi máquina, en el contenedor y en la CI.

## Niveles

Son tres niveles distintos y se eligen por separado:

- **Biblioteca de aserciones:** compara el valor obtenido con el esperado y, si no coincide, da un mensaje y marca el test como fallido.
- **Framework de test:** organiza los tests y subtests, y prepara o limpia datos antes y después de cada uno.
- **Herramienta CLI:** encuentra los tests, los ejecuta y da el resultado.

Las opciones las he buscado en la sección Testing de [awesome-go](https://github.com/avelino/awesome-go#testing) y en [pkg.go.dev](https://pkg.go.dev). De cada candidata he mirado su `go.mod` para ver las dependencias directas y la fecha de su último commit.

## Framework y CLI

### Criterios

1. **Sin escribir en el directorio del código fuente:** o, si escribe algo, que la ruta se pueda configurar, porque en el contenedor (objetivo 5) ese directorio será de solo lectura.
2. **Sin instalaciones:** no hace falta instalar nada aparte de Go y el gestor de tareas para ejecutarlo en el contenedor y en la CI.
3. **Pocas dependencias:** cada dependencia directa se descarga con just install en cada construcción del contenedor y en cada ejecución de la CI, y es código de terceros que hay que mantener actualizado. Descarto las opciones que arrastran otro framework.

### Opciones

- **[`testing`](https://pkg.go.dev/testing) + `go test`** (framework y CLI): vienen con Go, así que no añaden dependencias ni hay que instalar nada. testing tiene subtests, preparación y limpieza y ejecución en paralelo. go test guarda la caché de compilación y de resultados en GOCACHE y los módulos descargados en GOMODCACHE, y las dos rutas se configuran con variables de entorno. No modifica go.mod ni go.sum: go.sum solo cambia al añadir una dependencia con go get, y eso se hace en desarrollo. Cumple los tres criterios.
- **[Ginkgo](https://github.com/onsi/ginkgo) v2.34.0** (framework BDD con CLI opcional): sus tests también se ejecutan con go test, así que no obliga a instalar nada, pero añade unas diez dependencias directas. No cumple el criterio 3.
- **[gotestsum](https://github.com/gotestyourself/gotestsum) v1.13.0** (solo CLI): formatea la salida de go test. Hay que instalarlo en el contenedor y en la CI, así que no cumple el criterio 2, y lo que aporta no resuelve ningún problema de la HU001.

### Elección

testing como framework y go test como CLI, mediante la tarea just test. Es la única opción que cumple los tres criterios.

## Biblioteca de aserciones

### Criterios

Fijados antes de mirar las opciones:

1. **Pocas dependencias:** por el mismo motivo que en el framework, descarto las que arrastran otro framework, y entre las demás prefiero las que añaden menos.
2. **Mensaje de fallo:** si dos listas no coinciden, el mensaje muestra la diferencia sin escribirla a mano.
3. **Tipos:** comparar valores de tipos distintos es un error de compilación, no un fallo al ejecutar.
4. **Complejidad ciclomática mínima en los tests:** las comprobaciones no añaden ramas al test.
5. **Mantenida:** algún cambio en los dos últimos años.

### Opciones

testing no tiene aserciones: se compara a mano con if y t.Errorf.

- **Sin biblioteca** (`if` + `t.Errorf`): no añade dependencias y, con slices.Equal, los tipos distintos se detectan al compilar. No cumple el criterio 2, porque cada mensaje de fallo se escribe a mano y no muestra la diferencia entre las listas, ni el 4, porque cada comprobación es un if.
- **[testify](https://github.com/stretchr/testify) v1.12.1**: añade dos dependencias, muestra la diferencia y se mantiene (último cambio en septiembre de 2026). No cumple el criterio 3: compara valores interface{}, así que un error de tipo solo aparece al ejecutar.
- **[gotest.tools](https://github.com/gotestyourself/gotest.tools) v3.5.2**: añade dos dependencias, muestra la diferencia con go-cmp y se mantiene (septiembre de 2026). No cumple el criterio 3, por el mismo motivo que testify.
- **[Gomega](https://github.com/onsi/gomega) v1.44.0**: pensada para Ginkgo. Añade cinco dependencias, entre ellas Ginkgo y protobuf, y tampoco comprueba los tipos al compilar. No cumple los criterios 1 y 3.
- **[matryer/is](https://github.com/matryer/is) v1.4.1**: no añade dependencias, pero no muestra la diferencia, no comprueba los tipos y su último cambio es de mayo de 2023. No cumple los criterios 2, 3 y 5.
- **[alecthomas/assert](https://github.com/alecthomas/assert) v2.11.0**: añade dos dependencias pequeñas (repr y gotextdiff), muestra la diferencia y, al ser genérica, comparar tipos distintos no compila. Su último cambio es de octubre de 2025. Cumple los cinco criterios.

El mismo test, roto a propósito (el sábado se espera un hueco en el horno y se obtiene en el teléfono), con las tres finalistas:

![Mensajes de fallo de las tres finalistas](../img/Objetivo-4/mensajes-fallo.png)

- **Sin biblioteca:** imprime las dos listas completas, y hay que encontrar a mano qué elemento cambia.
- **testify:** imprime las dos listas completas y después un Diff que señala Horno frente a Telefono, con los días como números (Dia: 6).
- **alecthomas/assert:** muestra solo la parte que cambia, con el día por su nombre. Omite los campos con valor cero y, como el domingo es time.Weekday(0), ese elemento aparece sin Dia. Lo tengo en cuenta en los tests de turnos de domingo.

### Elección

alecthomas/assert, porque es la única que cumple los cinco criterios.

## Principios F.I.R.S.T.

- **Fast:** los tests no leen ficheros ni usan la red; trabajan solo con estructuras en memoria. El paquete entero se ejecuta en milisegundos.
- **Independent:** cada subtest crea su propio cuadrante, su demanda y sus trabajadores. No hay estado compartido entre tests ni importa el orden en que se ejecutan; lo único común son turnos, que son valores que no cambian.
- **Repeatable:** no se usa la hora actual ni nada aleatorio. Los map de Go no tienen orden, así que los turnos, los puestos y los trabajadores se recorren siempre en el mismo. 
- **Self-validating:** cada test termina en una aserción de alecthomas/assert y pasa o falla sin tener que mirar la salida. Los tests no tienen if ni for, así que su complejidad ciclomática es 1.
- **Timely:** cada test se escribió antes que su código. Primero fallaba porque la función no existía, y después se escribió el código hasta que pasó. Cada issue se resuelve con el commit que incluye su test.

Los errores también se testean: en Go no hay excepciones, se devuelven errores. Al crear un trabajador sin horas de contrato o sin puestos, NewTrabajador devuelve un TrabajadorInvalidoError con el nombre del trabajador y el motivo. El test comprueba con assert.Equal que el error es exactamente ese, y con assert.EqualError que el mensaje dice qué trabajador falla y por qué.
