function Greeting({ name }) {
    return <p id="greet">Hello, {name}!</p>;
}

export default function App() {
    return (
        <div>
            <Greeting name="Ada" />
        </div>
    );
}
