import { readFile } from 'node:fs';
const file = process.argv[2] ?? 'note.txt';
readFile(file, 'utf8', (err, contents) => {
    if (err) return;
    console.log(contents.toUpperCase());
});
