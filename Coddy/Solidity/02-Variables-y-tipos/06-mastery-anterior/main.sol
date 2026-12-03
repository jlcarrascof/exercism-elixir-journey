// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(int256 first, int256 second) external view {
        // Guarda first y second en variables locales con signo
        int256 lecturaFirst = first;
        int256 lecturaSecond = second;
        // Imprime la segunda lectura (second) antes que la primera (first)
        console.log(lecturaSecond);
        // Imprime la primera lectura (first) después
        console.log(lecturaFirst);
    }
}