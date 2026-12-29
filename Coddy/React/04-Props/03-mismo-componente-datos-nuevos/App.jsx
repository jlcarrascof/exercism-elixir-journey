function Badge({ label }) {
    return <span>{label}</span>;
}

export default function App() {
    return (
        <div id="badges">
            <Badge label="New" />
            <Badge label="Sale" />
        </div>
    );
}
