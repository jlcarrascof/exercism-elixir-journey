// Tu herramienta de notas comienza aquí.
// node notes.js add Buy milk debería imprimir: Adding: 1. Buy milk
import { formatNote } from './format.js';

const args = process.argv.slice(2);
const action = args[0];
const nota = args.slice(1).join(' ');
const owner = process.env.NOTES_OWNER ?? 'you';

if (action === 'add') {
    console.log('Adding: ' + formatNote(1, nota));
} else if (action === 'list') {
    console.log('Notes for ' + owner);
    console.log('No notes yet');
} else if (action === undefined) {
    console.error('Usage: node notes.js <command> [words]');
    process.exit(1);
} else {
    console.error('Unknown command: ' + action);
    console.error('Usage: node notes.js <command> [words]');
    process.exit(1);
}
