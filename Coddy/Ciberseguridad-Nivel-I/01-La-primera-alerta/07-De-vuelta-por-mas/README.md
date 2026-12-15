# De vuelta por más

**Tipo:** Desafío
**Estado:** Completado en Coddy.

## Qué pide el ticket

Una dirección nueva está probando muchas contraseñas en el correo de Lumen y logró iniciar sesión en una cuenta. Hay que identificar la IP atacante y la cuenta comprometida, detener los intentos, restablecer la contraseña de esa cuenta y exigir MFA. La respuesta debe proteger esa cuenta sin bloquear a las demás personas de la empresa.

## Leer la alerta sin confundir intentos con accesos

La captura muestra una alerta de muchos inicios fallidos en `mail`: 71 intentos fallidos en 8 cuentas desde las 14:06. Las fuentes que aparecen son:

- `203.0.113.55`: 69 intentos fallidos en 8 cuentas. Es el origen sospechoso que conviene investigar primero.
- `198.51.100.21`: 2 intentos fallidos en 1 cuenta. Un par de fallos no bastan para concluir que esta dirección sea la atacante.

Un evento `LOGIN_FAILED` solo prueba que un intento falló. Para identificar la cuenta que consiguió entrar, hay que encontrar un evento `LOGIN_OK` y leer sus campos `user=` e `ip=`. No se debe deducir la cuenta comprometida a partir de la lista de intentos fallidos.

La alerta posterior al bloqueo también aclara que `203.0.113.45`, bloqueada durante un incidente anterior, no participó en este ataque. No confundas esa dirección antigua con `203.0.113.55`.

## Investigar quién inició sesión

En **Registros**, busca el evento exitoso relacionado con la alerta de `mail` y copia exactamente la cuenta y la IP. También se puede filtrar el registro por la fuente más sospechosa:

```text
seclab logs --ip 203.0.113.55
```

Busca una línea con `LOGIN_OK`, por ejemplo:

```text
... LOGIN_OK user=ACCOUNT ip=ADDRESS
```

`ACCOUNT` y `ADDRESS` son marcadores: reemplázalos con los valores reales de la línea. Si el filtro no muestra el acceso exitoso, revisa la alerta **Con sesión iniciada ahora** y los registros de `mail` alrededor de la hora del incidente. No bloquees `198.51.100.21` ni cambies una cuenta hasta confirmar la evidencia.

## Contener el incidente sin interrumpir a todos

Los registros confirmaron `203.0.113.55` como la fuente atacante y `ken` como la cuenta afectada. Ejecuta las acciones en este orden para detener los intentos antes de asegurar la cuenta:

1. Bloquea solo la IP atacante en el perímetro:

   ```text
   seclab block 203.0.113.55
   ```

   Bloquear esta fuente evita más intentos desde ella; no deshabilita las demás cuentas de Lumen.

   **Resultado observado en Coddy:**

   ```text
   Blocked 203.0.113.55 at the company's edge.

   Then, from 14:20 to 14:21:
     ken's session from 203.0.113.55 ended (address blocked)
     5 sign-in attempts from 203.0.113.55: refused at the edge
   ```

   Esto confirma que se terminó la sesión del atacante y que cinco intentos fueron rechazados. El cambio afectó a la sesión comprometida, no a las demás cuentas.

2. Restablece la contraseña de la cuenta comprometida:

   ```text
   seclab reset ken
   ```

   El laboratorio cierra las sesiones existentes de esa cuenta. Esto es intencional: la persona podrá volver a iniciar sesión con su contraseña nueva. No deshabilites ni borres la cuenta.

   **Resultado observado en Coddy:**

   ```text
   Password reset for ken. Every session they had is signed out.

   Then, from 14:21 to 14:22:
     ken's session from 198.51.100.40 ended (password reset)
     5 sign-in attempts from 203.0.113.55: refused at the edge
     1 sign-in attempt from 203.0.113.56: failed (wrong password)
   ```

   El restablecimiento cerró las sesiones de Ken y la IP ya bloqueada siguió siendo rechazada. Apareció un intento fallido desde una IP nueva, `203.0.113.56`. Un solo fallo no basta para atribuirla al ataque ni para bloquearla, así que no se interrumpió el acceso desde esa dirección.

3. Exige autenticación multifactor para esa misma cuenta:

   ```text
   seclab mfa ken on
   ```

   MFA añade una segunda comprobación, así que conocer la contraseña ya no basta para iniciar sesión. No es necesario activarlo para toda la empresa para resolver este ticket.

   **Resultado observado en Coddy:**

   ```text
   MFA is on for ken.

   Then, from 14:22 to 14:23:
     5 sign-in attempts from 203.0.113.55: refused at the edge
   ```

   Esto confirma que MFA quedó activado para Ken y que los nuevos intentos desde la IP atacante siguieron siendo rechazados.

## Verificar la respuesta

- La salida de `seclab block` confirma que se bloqueó la IP atacante y que sus intentos posteriores se rechazaron.
- La salida de `seclab reset` confirma que se reemplazó la contraseña y se cerraron las sesiones de la cuenta afectada.
- La salida de `seclab mfa` confirma que MFA quedó activado para esa cuenta.
- Que esa persona aparezca temporalmente sin sesiones después del restablecimiento es esperado; podrá volver a entrar con la nueva contraseña y completar MFA.
- Coddy aceptó el desafío al pulsar **Comprobar**.

## Evidencia de los registros

La salida de `seclab logs --ip 203.0.113.55` confirma:

```text
2026-10-20 14:12:24 mail LOGIN_OK user=ken ip=203.0.113.55
2026-10-20 14:14:30 mail MAIL_READ user=ken ip=203.0.113.55 folder=orders
```

El primer evento identifica la cuenta `ken` como la cuenta que inició sesión correctamente desde la IP atacante. El segundo confirma que esa sesión leyó la carpeta `orders`. Los numerosos `LOGIN_FAILED` anteriores muestran el intento de adivinar contraseñas; no significan que las otras siete cuentas también hayan sido comprometidas.

Después del restablecimiento apareció un único intento fallido desde `203.0.113.56`. No hay evidencia suficiente para atribuir esa dirección al ataque; bloquearla solo por ese fallo habría podido interrumpir a una persona legítima.

## Estado del desafío

Desafío aceptado en Coddy. Se identificó y bloqueó `203.0.113.55`, se restableció la contraseña de Ken y se activó MFA para su cuenta. Se dejó sin bloquear `203.0.113.56` porque solo se observó un intento fallido, insuficiente para atribuirla al ataque.
