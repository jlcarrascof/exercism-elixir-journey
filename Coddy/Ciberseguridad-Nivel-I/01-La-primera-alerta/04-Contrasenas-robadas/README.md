# Contraseñas robadas

**Tipo:** Teoría + Práctica
**Estado:** Completado en Coddy.

## La situación, desde cero

El ticket dice que una persona no autorizada entró al correo de Mia y pudo conocer su contraseña. Desde ese momento, hay que considerar que la contraseña dejó de ser secreta.

La lección anterior bloqueó la dirección IP usada por el atacante. Eso corta nuevas conexiones desde esa dirección, pero no cambia la contraseña: alguien que ya la conoce podría probarla desde otra red o dispositivo. Por eso se necesita una medida distinta: restablecer la contraseña de Mia.

El objetivo es proteger la cuenta sin quitarle a Mia el acceso a su trabajo. **Restablecer una contraseña no es lo mismo que deshabilitar o borrar la cuenta.** Mia podrá volver a entrar usando la nueva contraseña.

## Qué es una sesión

Después de iniciar sesión, un servicio suele mantener una sesión para recordar que esa persona ya se autenticó. Así, no necesita escribir la contraseña cada vez que abre otra página. Esa sesión puede seguir activa en el correo aunque se haya bloqueado la IP desde la que se creó.

Por eso, cambiar la contraseña no basta si el atacante todavía conserva una sesión abierta. En este laboratorio, el restablecimiento también cierra todas las sesiones actuales de Mia.

## Qué hacer en el laboratorio

Restablece la contraseña de la cuenta afectada:

```text
seclab reset mia
```

El resultado esperado es:

```text
Password reset for mia. Every session they had is signed out.
```

Esto confirma dos cosas: la contraseña anterior se reemplazó y las sesiones abiertas de Mia se cerraron. Después, comprueba el estado de sus sesiones:

```text
seclab sessions mia
```

El resultado esperado es:

```text
mia is not signed in anywhere.
```

Que Mia no tenga sesiones abiertas justo después del restablecimiento es lo esperado. No significa que su cuenta haya sido deshabilitada: podrá iniciar sesión de nuevo con la nueva contraseña.

## Resultado observado

```text
Password reset for mia. Every session they had is signed out.

Then, from 09:13 to 09:14:
  mia's session from 198.51.100.31 ended (password reset)
  1 sign-in attempt from 203.0.113.81: failed (wrong password)
```

El resultado confirma que la sesión anterior de Mia se cerró y que un intento posterior con la contraseña incorrecta falló. Esto ilustra por qué el bloqueo de una IP no bastaba: otro intento puede venir de una dirección distinta.

## Verificación de sesiones

```text
seclab sessions mia
```

Resultado observado:

```text
mia is not signed in anywhere.
```

Esto confirma que el restablecimiento cerró las sesiones activas de Mia. La alerta de intentos fallidos y el bloqueo de IP pertenecen al contexto anterior; para este ticket había que restablecer la contraseña de **Mia**, sin deshabilitar su cuenta.

## Estado del desafío

El usuario confirmó que Coddy aceptó el desafío al pulsar **Comprobar**.
