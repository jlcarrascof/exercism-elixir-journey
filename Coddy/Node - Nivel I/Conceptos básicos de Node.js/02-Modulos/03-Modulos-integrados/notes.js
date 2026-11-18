// Tu herramienta de notas comienza aquí.
// node notes.js add Buy milk debería imprimir: Adding: 1. Buy milk
import { formatNote } from './format.js';
import store from './store.js';
import path from 'node:path';

const args = process.argv.slice(2);
const action = args[0];
const nota = args.slice(1).join(' ');
const owner = process.env.NOTES_OWNER ?? 'you';

if (action === 'add') {
    const num = store.add(nota);
    console.log('Adding: ' + formatNote(num, nota));
} else if (action === 'list') {
    console.log('Notes for ' + owner);
    if (store.notes.length === 0) {
        console.log('No notes yet');
    } else {
        store.notes.forEach((text, index) => {
            console.log(formatNote(index + 1, text));
        });
    }
} else if (action === 'where') {
    const filePath = path.join(process.cwd(), 'notes.json');
    console.log(filePath);
    console.log(path.basename(filePath));
} else if (action === undefined) {
    console.error('Usage: node notes.js <command> [words]');
    process.exit(1);
} else {
    console.error('Unknown command: ' + action);
    console.error('Usage: node notes.js <command> [words]');
    process.exit(1);
}
