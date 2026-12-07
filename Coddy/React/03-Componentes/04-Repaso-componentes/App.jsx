function Header() {
    return <h1 id="title">Coddy Shop</h1>;
}

function Badge() {
    return <span>★</span>;
}

export default function App() {
    return (
        <div>
            <Header />
            <div id="badges">
                <Badge />
                <Badge />
            </div>
        </div>
    );
}
