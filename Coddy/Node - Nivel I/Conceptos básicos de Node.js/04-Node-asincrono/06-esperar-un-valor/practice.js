import { readFile } from 'node:fs/promises';
const text = await readFile(process.argv[2] ?? 'note.txt', 'utf8');
console.log(text.toUpperCase());
