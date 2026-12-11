# Detener un ataque

**Tipo:** Teoría + Práctica  
**Estado:** Completado en Coddy.

## ¿De qué trata?

Cuando alguien intenta iniciar sesión, el laboratorio registra la dirección IP desde la que llega la conexión y cuántos intentos de inicio de sesión fallaron. Una IP identifica el origen de una conexión en la red; por sí sola, no demuestra quién está usando ese dispositivo.

Si la alerta muestra actividad sospechosa, se puede bloquear esa dirección en el perímetro de la empresa para impedir nuevos intentos desde ella. El bloqueo afecta solo a esa IP: no bloquea a los demás usuarios ni resuelve por sí mismo una cuenta cuya contraseña ya haya sido descubierta.

Por eso, antes de bloquear, hay que revisar la alerta y escoger únicamente la dirección relacionada con el ataque. Un compañero que se equivoca una vez al escribir su contraseña no debería perder el acceso.

## Desafío

El ticket de Sam indica que alguien está intentando adivinar contraseñas en el servidor de correo. Hay que localizar el origen sospechoso en la alerta y bloquear solo esa dirección.

En esta práctica, la alerta mostraba:

- `203.0.113.45`: 59 intentos fallidos en 8 cuentas.
- `198.51.100.14`: 2 intentos fallidos en 1 cuenta.

La actividad del primer origen coincide con el ataque descrito en el ticket. La segunda dirección muestra pocos fallos y no se debe bloquear indiscriminadamente.

## Comando utilizado

```text
seclab block 203.0.113.45
```

`ADDRESS` en las instrucciones es un marcador de posición: se reemplaza por la IP encontrada en la alerta. En Coddy, también se puede hacer clic en la dirección para añadirla al comando.

## Resultado observado

```text
Blocked 203.0.113.45 at the company's edge.

Then, from 09:12 to 09:13:
mia's session from 203.0.113.45 ended (address blocked)
6 sign-in attempts from 203.0.113.45: refused at the edge
```

El laboratorio avanzó un minuto al aplicar el cambio. El resumen de ese minuto confirma que la sesión de esa IP terminó y que seis intentos fueron rechazados en el perímetro. En este contexto, **perímetro** significa el límite de red donde la empresa puede filtrar conexiones antes de que lleguen al servicio.

Si se bloquea por error a alguien, se puede retirar el bloqueo con:

```text
seclab unblock ADDRESS
```

## Evidencia y estado

La captura compartida muestra el comando, el bloqueo de `203.0.113.45` y los seis intentos rechazados. El usuario confirmó que Coddy aprobó el desafío al pulsar **Comprobar**.
