import { existsSync, readFileSync, writeFileSync } from 'node:fs';

const file = 'notes.json';

const store = {
    notes: existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')) : [],
    add(text) {
        this.notes.push(text);
        writeFileSync(file, JSON.stringify(this.notes, null, 2));
        return this.notes.length;
    },
};

export default store;
