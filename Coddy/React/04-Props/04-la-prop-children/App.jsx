function Card({ children }) {
    return <div className="card">{children}</div>;
}

export default function App() {
    return (
        <div>
            <Card>
                <p id="card-text">Welcome aboard</p>
            </Card>
        </div>
    );
}
