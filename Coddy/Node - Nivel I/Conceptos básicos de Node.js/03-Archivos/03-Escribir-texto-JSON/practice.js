import { writeFileSync, readFileSync } from 'node:fs';

const notes = process.argv.length > 2 ? process.argv.slice(2) : ['Buy milk', 'Call Ada'];

writeFileSync('saved.json', JSON.stringify(notes));
console.log(readFileSync('saved.json', 'utf8'));
