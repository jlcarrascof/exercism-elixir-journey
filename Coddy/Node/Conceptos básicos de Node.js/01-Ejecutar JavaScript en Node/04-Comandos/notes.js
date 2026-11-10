// Tu herramienta de notas comienza aquí.
// node notes.js add Buy milk debería imprimir: Adding: Buy milk
const args = process.argv.slice(2);
const action = args[0];
const nota = args.slice(1).join(' ');

if (action === 'add') {
    console.log('Adding: ' + nota);
} else if (action === 'list') {
    console.log('No notes yet.');
} else {
    console.log('Unknown command: ' + action);
}
