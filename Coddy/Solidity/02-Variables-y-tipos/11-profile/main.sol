// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;
import "forge-std/console.sol";
contract Main {
    function main(string memory label, uint256 points, bool verified) external view {
        // Almacena label en una variable local
        string memory profileLabel = label;
        // Almacena points en una variable local
        uint256 profilePoints = points;
        // Almacena verified en una variable local
        bool isVerified = verified;
        // Imprime la etiqueta
        console.log(profileLabel);
        // Imprime los puntos
        console.log(profilePoints);
        // Imprime el indicador de verificación
        console.log(isVerified);
    }
}