# Autenticación multifactor

**Tipo:** Teoría + Práctica
**Estado:** Completado en Coddy.

## La idea, desde cero

Autenticarse significa demostrar que eres quien dices ser para poder entrar a una cuenta. Normalmente se empieza con una contraseña: algo que la persona sabe.

El problema es que una contraseña se puede robar. La autenticación multifactor, o MFA, añade otra comprobación independiente. En este curso, es un código que llega al teléfono. Así, quien solo conoce la contraseña no debería poder entrar sin completar también esa segunda comprobación.

En palabras sencillas: la contraseña es una llave; MFA añade una segunda cerradura. MFA no vuelve una cuenta imposible de atacar, pero hace que una contraseña robada por sí sola no baste.

## Qué pide el ticket

Dana quiere proteger a **todas las personas de Finanzas**. Antes de cambiar nada, hay que consultar quién pertenece al grupo y luego activar MFA para cada miembro. Activarlo para una persona no lo activa automáticamente para las demás.

La consulta ejecutada en el laboratorio muestra que el grupo `finance` tiene estos miembros:

```text
finance: invoices, supplier payments and payroll
  members: dana, omar
```

Por lo tanto, hay que proteger tanto a Dana como a Omar. Si una captura anterior difiere, usa el resultado más reciente de `seclab groups finance`. Ken y el grupo `support` que aparecen en la explicación son ejemplos, no forman parte de este ticket.

## Pasos en el laboratorio

Primero, confirma la lista de miembros del grupo:

```text
seclab groups finance
```

Luego activa MFA para cada persona de Finanzas, una cuenta a la vez:

```text
seclab mfa dana on
```

```text
seclab mfa omar on
```

El laboratorio confirmó cada cambio:

```text
MFA is on for dana.

Then, from 09:14 to 09:15:
  1 sign-in attempt from 203.0.113.82: failed (wrong password)

MFA is on for omar.

Then, from 09:15 to 09:16:
  omar's right password, from 203.0.113.82: stopped by MFA
```

El intento fallido de Dana indica que en ese minuto alguien proporcionó una contraseña incorrecta; no demuestra que MFA haya detenido ese intento. La evidencia clara del segundo factor es la de Omar: se usó la contraseña correcta, pero el acceso se detuvo porque faltaba completar MFA. Cada cambio avanzó un minuto, y el atacante siguió intentando durante ese tiempo.

## Por qué importa el orden

Consultar el grupo primero evita proteger por error a personas de otro departamento o dejar fuera a alguien que sí pertenece a Finanzas. La instrucción advierte que cada cambio hace avanzar el reloj de la empresa y que el atacante puede seguir intentando entrar mientras trabajas. Por eso, la respuesta precisa es revisar el grupo y cambiar solo las cuentas de Dana y Omar, no activar MFA para toda la empresa.

## Estado de la práctica

La salida más reciente del terminal confirma que el grupo incluye a Dana y Omar y que MFA quedó activado en ambas cuentas. El usuario confirmó que Coddy aceptó el desafío al pulsar **Comprobar**.
