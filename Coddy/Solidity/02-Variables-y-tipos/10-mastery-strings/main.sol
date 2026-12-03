// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(string memory left, string memory right) external view {
        // Imprime left
        console.log(left);
        // Imprime right
        console.log(right);
        // Imprime left nuevamente
        console.log(left);
    }
}