import { existsSync, readFileSync } from 'node:fs';

const notes = existsSync('notes.json')
    ? JSON.parse(readFileSync('notes.json', 'utf8'))
    : [];

const store = {
    notes,
    add(text) {
        this.notes.push(text);
        return this.notes.length;
    },
};

export default store;
