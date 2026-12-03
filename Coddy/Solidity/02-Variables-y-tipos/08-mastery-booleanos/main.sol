// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(bool requested) external view {
        // Copia requested en una variable local
        bool status = requested;
        // Imprime el valor original de status (requested)
        console.log(status);
        // Establece status en false
        status = false;
        // Imprime el valor de status después de establecerlo en false
        console.log(status);
    }
}