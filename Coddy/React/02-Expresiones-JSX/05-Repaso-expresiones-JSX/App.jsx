function shout(text) {
    return text.toUpperCase() + '!';
}

export default function App() {
    const item = 'coffee';
    const price = 4;
    const quantity = 3;
    return (
        <div>
            <h1 id="header">{shout(item)}</h1>
            <p id="count">{quantity} cups</p>
            <p id="total">Total: {price * quantity}</p>
        </div>
    );
}
