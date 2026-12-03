const text = process.argv[2] ?? '["Buy milk","Call Ada","Read"]';
const scores = JSON.parse(text);  // Parseamos el JSON para obtener el array
console.log(scores[0]);      // Imprime "Buy milk" (primer elemento)
console.log(scores.length); // Imprime 3 (cantidad de elementos)
