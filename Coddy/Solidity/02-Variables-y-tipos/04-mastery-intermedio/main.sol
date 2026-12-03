// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 first, uint256 second) external view {
        // Imprime Second: seguido del valor de second
        console.log("Second:");
        console.log(second);
        // Imprime First: seguido del valor de first
        console.log("First:");
        console.log(first);
    }
}