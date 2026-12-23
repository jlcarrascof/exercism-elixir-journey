// Haz que estas líneas se impriman en orden numérico sin moverlas.
// En su lugar, envuélvelas en queueMicrotask y setTimeout.
setTimeout(() => console.log('4 timeout later'), 10);
setTimeout(() => console.log('3 timeout'), 0);
queueMicrotask(() => console.log('2 microtask'));
console.log('1 sync');
