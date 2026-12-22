import { readFile } from './reader.js';
const [noteFile = 'note.txt', ownerFile = 'owner.txt'] = process.argv.slice(2);
const [note, owner] = await Promise.all([
    readFile(noteFile, 'utf8'),
    readFile(ownerFile, 'utf8'),
]);
console.log(owner + ': ' + note);
