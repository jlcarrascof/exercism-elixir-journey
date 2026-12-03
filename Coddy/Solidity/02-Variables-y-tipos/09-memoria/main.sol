// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(string memory title) external view {
        // Copia el title proporcionado en una cadena local llamada caption
        string memory caption = title;
        // Imprime caption
        console.log(caption);
    }
}