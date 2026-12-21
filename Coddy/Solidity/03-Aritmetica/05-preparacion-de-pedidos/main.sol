// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 items, uint256 capacity) external view {
        // Escribe tu solución aquí.
        console.log(items / capacity);
        console.log(items % capacity);
        console.log(items / capacity * capacity);
    }
}
