// Tu herramienta de notas comienza aquí.
// node notes.js add Buy milk debería imprimir: Adding: Buy milk
const args = process.argv.slice(2);
const nota = args.slice(1).join(' ');
console.log('Adding: ' + nota);
