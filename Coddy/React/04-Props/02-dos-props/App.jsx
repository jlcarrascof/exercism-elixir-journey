function Product({ name, price }) {
    return <p id="product">{name} costs ${price}</p>;
}

export default function App() {
    return (
        <div>
            <Product name="Laptop" price={999} />
        </div>
    );
}
