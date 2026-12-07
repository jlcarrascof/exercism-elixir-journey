import { existsSync, readFileSync, writeFileSync } from 'node:fs';

const file = 'notes.json';

function loadNotes() {
    if (!existsSync(file)) {
        return [];
    }

    try {
        return JSON.parse(readFileSync(file, 'utf8'));
    } catch (err) {
        const message = err.message.replace(/\s+/g, ' ').trim();
        console.error(`notes.json is damaged: ${message}`);
        process.exit(1);
    }
}

const store = {
    notes: loadNotes(),
    save() {
        writeFileSync(file, JSON.stringify(this.notes, null, 2));
    },
    add(text) {
        this.notes.push(text);
        this.save();
        return this.notes.length;
    },
    remove(n) {
        const [text] = this.notes.splice(n - 1, 1);
        this.save();
        return text;
    },
};

export default store;
