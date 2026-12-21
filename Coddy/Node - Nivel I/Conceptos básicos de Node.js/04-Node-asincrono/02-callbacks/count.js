import fs from 'node:fs';

const file = process.argv[2] ?? 'notes.json';

console.log('Reading...');
fs.readFile(file, 'utf8', (err, text) => {
    if (err) {
        console.log(`Cannot read ${file}`);
    } else {
        const notes = JSON.parse(text);
        console.log(`${notes.length} notes`);
    }
    console.log('Done');
});
