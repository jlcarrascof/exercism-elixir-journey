// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 stock) external view {
        // Escribe tu solución aquí.
        uint256 available = stock;
        console.log(available);
    }
}
