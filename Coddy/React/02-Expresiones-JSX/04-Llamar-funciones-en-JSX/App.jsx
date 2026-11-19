function fullName(first, last) {
    return first + ' ' + last;
}

export default function App() {
    return (
        <div>
            <p id="author">{fullName('Grace', 'Hopper')}</p>
        </div>
    );
}
