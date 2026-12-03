// Un módulo antiguo, escrito al estilo de CommonJS.
function countWords(notes) {
    let total = 0;
    for (const note of notes) {
        const words = note.trim().split(/\s+/).filter(Boolean);
        total += words.length;
    }
    return total;
}

module.exports = { countWords };
