// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 minutesTotal) external view {
        // Escribe tu solución aquí.
        console.log(minutesTotal / 60);
        console.log(minutesTotal / 60 / 8);
    }
}
