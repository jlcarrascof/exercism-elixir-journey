// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(int256 adjustment) external view {
        // Copia adjustment a una variable local llamada delta
        int256 delta = adjustment;
        // Imprime delta
        console.log(delta);
    }
}