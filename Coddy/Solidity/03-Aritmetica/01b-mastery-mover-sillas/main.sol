// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 left, uint256 right, uint256 moved) external view {
        // Escribe tu solución aquí.
        console.log(left - moved);
        console.log(right + moved);
    }
}
