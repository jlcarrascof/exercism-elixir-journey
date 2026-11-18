export default function App() {
    const level = 'warning';
    return (
        <div>
            <p id="alert" className={level}>Disk space is low</p>
        </div>
    );
}
