// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(bool active) external view {
        // Copia active en un booleano local isOpen
        bool isOpen = active;
        // Imprime isOpen
        console.log(isOpen);
    }
}