# La tríada CIA

**Tipo:** Teoría + Práctica
**Estado:** Completado en Coddy.

## La idea, desde cero

La tríada CIA reúne tres objetivos que ayudan a pensar qué significa proteger la información y los sistemas. CIA son las iniciales en inglés de **Confidentiality, Integrity, Availability**. En español: **confidencialidad, integridad y disponibilidad**.

No son tres herramientas ni tres comandos: son tres preguntas para clasificar el daño:

1. **Confidencialidad:** ¿Alguien sin permiso pudo ver información privada?
2. **Integridad:** ¿Alguien cambió información sin permiso?
3. **Disponibilidad:** ¿Las personas legítimas pudieron seguir usando el sistema cuando lo necesitaban?

### Confidencialidad: quién puede ver la información

Se vulnera la confidencialidad si alguien accede a información que debía permanecer privada. Por ejemplo, leer la nómina de otra persona sin autorización expone datos privados, aunque no los cambie.

### Integridad: si la información sigue siendo correcta

Se vulnera la integridad si alguien cambia datos o contenido sin autorización. Por ejemplo, alterar el precio de un producto o editar una página sin permiso significa que la información ya no es confiable.

### Disponibilidad: si el servicio puede usarse

Se vulnera la disponibilidad si un servicio deja de estar accesible para quienes sí tienen permiso para usarlo. Por ejemplo, un ataque que tumba la tienda en línea impide que los clientes compren.

Un mismo incidente puede afectar más de un objetivo. En este desafío se menciona que el intruso leyó el correo y cambió una página: leer el correo afecta la confidencialidad, pero el ticket pide clasificar **el cambio**, así que el objetivo correspondiente es `integrity`.

## Desafío

Dana pide registrar dos hallazgos:

- `page`: el nombre exacto de la página que el intruso modificó.
- `hit`: cuál objetivo de la tríada fue afectado por esa modificación.

La página no se puede deducir solo del texto del ticket; hay que encontrarla en los registros. En los desafíos anteriores, la dirección bloqueada fue `203.0.113.45`. Filtra los registros por esa IP y busca el evento que indique que se editó o cambió una página:

```text
seclab logs --ip 203.0.113.45
```

En la salida compartida aparece este evento:

```text
2026-10-20 09:10:52 shop-web PAGE_EDITED user=mia ip=203.0.113.45 page=/offers prices=changed
```

Se lee así:

- `2026-10-20 09:10:52`: momento del cambio.
- `shop-web`: servicio donde ocurrió.
- `PAGE_EDITED`: se editó una página.
- `user=mia`: el cambio se hizo en la sesión de Mia.
- `ip=203.0.113.45`: dirección del intruso ya identificada.
- `page=/offers`: nombre o ruta de la página modificada.
- `prices=changed`: se modificaron los precios.

Por lo tanto, el hallazgo `page` es `/offers`. El evento `MAIL_READ` anterior confirma que el intruso también leyó el correo, lo cual afecta la confidencialidad. Pero para `hit`, el ticket pide clasificar el cambio de precios: como se alteró información sin autorización, afectó la integridad.

## Registrar los hallazgos

Registra la ruta de página tal como aparece en el campo `page=`:

```text
seclab answer page /offers
```

Coddy confirmó:

```text
Recorded your answer to page.
```

Para el objetivo afectado por el cambio no autorizado, registra:

```text
seclab answer hit integrity
```

El primer comando responde **qué** página cambió; el segundo, **qué propiedad de seguridad** afectó el cambio. La respuesta se escribe en inglés, como pide Coddy.

## Estado de la práctica

La captura anterior mostraba un filtro de inicios fallidos y no dejaba ver el cambio. La salida completa de `seclab logs --ip 203.0.113.45` reveló `/offers` y el cambio de precios. El usuario confirmó que Coddy aceptó el desafío al pulsar **Comprobar** después de registrar `page` y `hit`.
