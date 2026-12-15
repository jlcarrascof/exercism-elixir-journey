# Líneas de registro

**Tipo:** Teoría + Práctica
**Estado:** Completado en Coddy.

## ¿Qué es un registro?

Un registro es el historial que deja un sistema sobre lo que ocurrió. Cada línea representa un evento, como un inicio de sesión correcto, un intento fallido o el bloqueo de una dirección.

Los registros ayudan a reconstruir una secuencia: qué ocurrió, cuándo, en qué máquina y con qué cuenta o dirección IP. Son evidencia para investigar; no conviene asumir que dos eventos son iguales solo porque aparecen cerca uno del otro.

## Cómo leer una línea

Ejemplo de la teoría:

```text
2026-10-19 17:02:41 shop-web LOGIN_OK user=lee ip=192.0.2.50
```

Se lee de izquierda a derecha:

1. `2026-10-19 17:02:41`: fecha y hora del evento.
2. `shop-web`: máquina o servicio donde ocurrió.
3. `LOGIN_OK`: el inicio de sesión tuvo éxito. `LOGIN_FAILED` significa que falló.
4. `user=lee`: cuenta asociada al evento.
5. `ip=192.0.2.50`: dirección de origen de la conexión.

Los datos como `user=lee` e `ip=192.0.2.50` son campos con formato `nombre=valor`. Hay que copiar el valor exacto del campo que el ticket pide.

## Desafío

El ticket dice que la dirección del atacante ya tenía una sesión abierta en el correo cuando se bloqueó. Hay que encontrar en los registros el inicio de sesión exitoso de esa dirección y registrar la cuenta afectada con el nombre de hallazgo `account`.

La lección anterior identificó `203.0.113.45` como la dirección bloqueada e informó que terminó la sesión de `mia`. Para revisar el inicio de sesión, se filtran los registros por esa IP:

```text
seclab logs --ip 203.0.113.45
```

Entre los eventos de esa dirección, busca `LOGIN_OK` y lee el campo `user=`. No uses un `LOGIN_FAILED` para identificar la cuenta que consiguió entrar: ese evento solo indica un intento fallido.

## Registrar la respuesta

La palabra `account` es el nombre del hallazgo que pide el ticket; `mia` es el valor de la cuenta. En el laboratorio, se registra así:

```text
seclab answer account mia
```

El mensaje `Recorded your answer to account.` indica que el laboratorio guardó la respuesta. Después de pulsar **Comprobar**, Coddy aceptó el desafío.

## Nota sobre la captura

La terminal de la captura muestra que se registró `account mia`. Sin embargo, la hoja de registros visible tiene el filtro `ip:203.0.113.7 event:LOGIN_FAILED` y muestra eventos `BLOCKED` de `203.0.113.45`; no muestra la línea `LOGIN_OK` que el ticket pide investigar. Para comprobar la evidencia directamente en los registros, el filtro debe corresponder a `203.0.113.45` y hay que localizar su evento exitoso.

El ticket compartido solo pide registrar `account`; por tanto, el comando necesario para este desafío es `seclab answer account ...`.
