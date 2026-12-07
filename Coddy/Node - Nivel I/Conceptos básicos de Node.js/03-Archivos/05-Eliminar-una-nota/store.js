import { existsSync, readFileSync, writeFileSync } from 'node:fs';

const file = 'notes.json';

const store = {
    notes: existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')) : [],
    add(text) {
        this.notes.push(text);
        writeFileSync(file, JSON.stringify(this.notes, null, 2));
        return this.notes.length;
    },
    remove(index) {
        const [note] = this.notes.splice(index, 1);
        writeFileSync(file, JSON.stringify(this.notes, null, 2));
        return note;
    },
};

export default store;
