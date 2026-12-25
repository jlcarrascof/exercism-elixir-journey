function Item({ name, price }) {
    return <li>{name}: ${price}</li>;
}

function Card({ children }) {
    return <div className="card">{children}</div>;
}

export default function App() {
    return (
        <div>
            <Card>
                <ul id="menu">
                    <Item name="Tea" price={3} />
                    <Item name="Cake" price={5} />
                </ul>
            </Card>
        </div>
    );
}
