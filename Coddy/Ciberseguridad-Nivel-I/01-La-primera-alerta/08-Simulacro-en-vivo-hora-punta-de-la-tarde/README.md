# Simulacro en vivo: hora punta de la tarde

**Tipo:** Desafío
**Estado:** Completado en Coddy con sobresaliente.

## Aviso antes de empezar

El recuadro rojo de la captura advierte que, al pulsar **Empezar el simulacro**, el atacante hará un movimiento cada 45 segundos, hagas lo que hagas. Por eso, no empieces todavía: primero lee los registros, identifica la IP y la cuenta afectada, y prepara los comandos. Después inicia el simulacro y ejecuta la respuesta sin pausas innecesarias.

## Evidencia inicial de la captura

A las 16:30, antes de iniciar el simulacro, la alerta de `mail` muestra:

- 12 inicios fallidos en 7 cuentas desde las 16:10.
- `203.0.113.70`: 10 fallos en 7 cuentas; es el origen sospechoso que hay que investigar primero.
- `198.51.100.21`: 2 fallos en 1 cuenta; por sí solos, dos errores no bastan para afirmar que esta sea la IP atacante ni para bloquearla.

Los fallos no revelan qué cuenta consiguió entrar. Hay que confirmar la evidencia de acceso exitoso antes de actuar.

## Preparación antes de iniciar el reloj

1. En **Registros** o en el terminal, revisa la IP sospechosa:

   ```text
   seclab logs --ip 203.0.113.70
   ```

2. Busca un evento `LOGIN_OK`. En la salida compartida se encontraron estos eventos:

   ```text
   2026-10-20 16:24:10 mail LOGIN_OK user=priya ip=203.0.113.70
   2026-10-20 16:26:44 mail MAIL_READ user=priya ip=203.0.113.70 folder=inbox
   ```

   `LOGIN_OK` confirma que la dirección `203.0.113.70` accedió a la cuenta `priya`; `MAIL_READ` confirma que luego abrió su carpeta `inbox`. No deduzcas la cuenta de una línea `LOGIN_FAILED`.

3. La alerta muestra que `198.51.100.21` solo tiene 2 fallos en 1 cuenta, y que `203.0.113.45` y `203.0.113.55` están bloqueadas por incidentes anteriores, sin participación en este ataque. No las confundas con la fuente actual ni bloquees la IP con solo dos fallos.

4. Los comandos para la respuesta ya están identificados:

   ```text
   seclab block 203.0.113.70
   seclab reset priya
   seclab mfa priya on
   ```

## Respuesta durante el simulacro

Con IP y cuenta confirmadas, pulsa **Empezar el simulacro** y ejecuta el primer comando de inmediato. El atacante puede actuar cada 45 segundos, así que no pauses entre acciones:

1. Bloquea solo la IP atacante: `seclab block 203.0.113.70`.

   **Resultado observado en Coddy:**

   ```text
   Blocked 203.0.113.70 at the company's edge.

   Then, from 16:30 to 16:31:
     priya's session from 203.0.113.70 ended (address blocked)
     2 sign-in attempts from 203.0.113.70: refused at the edge
   ```

   El bloqueo terminó la sesión atacante y rechazó dos intentos durante ese minuto.
2. Restablece la contraseña robada: `seclab reset priya`. El laboratorio cerrará las sesiones de Priya, pero no deshabilitará su cuenta; podrá volver a iniciar sesión con su contraseña nueva.

   **Resultado observado en Coddy:**

   ```text
   Password reset for priya. Every session they had is signed out.

   Then, from 16:31 to 16:32:
     priya's session from 198.51.100.61 ended (password reset)
     1 sign-in attempt from 203.0.113.71: failed (wrong password)
   ```

   El restablecimiento cerró la sesión de Priya y los intentos desde la IP bloqueada siguieron siendo rechazados. El único fallo de `203.0.113.71` no demuestra que esa IP forme parte del ataque ni justifica bloquearla sin más evidencia.

3. Exige MFA para esa cuenta: `seclab mfa priya on`, para que una contraseña adivinada por sí sola no baste para entrar.

El atacante se mueve cada 45 segundos, pero no bloquees otras IP solo por un fallo aislado. Si aparece una fuente nueva, comprueba los registros y relaciónala con el incidente antes de bloquearla. El objetivo es detener al atacante y mantener el acceso de las personas legítimas.

**Resultado observado al activar MFA:**

```text
MFA is on for priya.

Then, from 16:33 to 16:34:
  priya's right password, from 203.0.113.72: stopped by MFA
```

La evidencia confirma que una contraseña correcta por sí sola no dio acceso a Priya: el segundo factor detuvo el inicio de sesión desde la IP nueva.

## Registrar los resultados

Después de cada comando, anota la salida y el intervalo de tiempo que informa Coddy. Comprueba especialmente que:

- la IP atacante quedó bloqueada y sus intentos fueron rechazados;
- se restableció la contraseña de la cuenta afectada y se cerraron sus sesiones;
- MFA quedó activado para esa cuenta;
- las cuentas legítimas no fueron deshabilitadas.

## Resultado final

Desafío finalizado y aprobado con sobresaliente en Coddy. Se bloqueó `203.0.113.70`, se restableció la contraseña de Priya y se activó MFA. El simulacro confirmó que un intento con la contraseña correcta desde `203.0.113.72` fue detenido por MFA.
