// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(uint256 count) external view {
        // Imprime count
        console.log(count);
        // Imprime items
        console.log("items");
    }
}