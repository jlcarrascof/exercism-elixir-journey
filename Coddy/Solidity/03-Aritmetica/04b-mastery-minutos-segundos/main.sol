// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 secondsTotal) external view {
        // Escribe tu solución aquí.
        console.log(secondsTotal / 60);
        console.log(secondsTotal % 60);
    }
}
