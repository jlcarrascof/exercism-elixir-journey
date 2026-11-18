// Las notas se guardan aquí hasta que el capítulo 3 las guarde en un archivo.
const store = {
    notes: ['Buy milk', 'Call Ada', 'Water the plants'],
    add(text) {
        this.notes.push(text);
        return this.notes.length;
    },
};

export default store;
