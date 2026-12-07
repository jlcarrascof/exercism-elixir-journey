function Title() {
    return <h1 id="page-title">Coddy Cooking</h1>;
}

function Footer() {
    return <p id="page-footer">Made with React</p>;
}

export default function App() {
    return (
        <div>
            <Title />
            <Footer />
        </div>
    );
}
