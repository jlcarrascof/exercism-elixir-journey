// Tu herramienta de notas empieza aquí.
// node notes.js add Buy milk debería imprimir: Command: add
const args = process.argv.slice(2);
console.log('Command: ' + args[0]);
