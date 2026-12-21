// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 tables, uint256 seats, uint256 spares) external view {
        // Escribe tu solución aquí.
        console.log(tables * seats + spares);
        console.log((tables + 1) * seats + spares);
    }
}
