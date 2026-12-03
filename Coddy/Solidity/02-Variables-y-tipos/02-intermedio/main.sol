// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 first, uint256 second) external view {
        // Almacena first en una variable llamada selected
        uint256 selected = first;
        // Reemplaza selected por second
        selected = second;
        // Imprime el valor final de selected
        console.log(selected);
        // Imprime el valor original de first
        console.log(first);
    }
}