const [action, ...rest] = process.argv.slice(2);

if (action === 'add') {
    console.log('Adding: ' + rest.join(' '));
} else if (action === 'list') {
    console.log('No notes yet.');
} else {
    console.log('Unknown command: ' + action);
}
