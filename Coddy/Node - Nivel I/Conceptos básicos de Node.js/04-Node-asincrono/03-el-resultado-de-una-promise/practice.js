import { readFile } from 'node:fs/promises';
const file = process.argv[2] ?? 'note.txt';
readFile(file, 'utf8').then((text) => {
    console.log('Note: ' + text);
});
