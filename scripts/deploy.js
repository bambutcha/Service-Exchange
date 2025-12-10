const hre = require("hardhat");

async function main() {
  console.log("🚀 Деплой ServiceExchange контракта...");

  const [deployer] = await hre.ethers.getSigners();
  console.log("Деплоер:", deployer.address);
  console.log("Баланс:", (await hre.ethers.provider.getBalance(deployer.address)).toString());

  const ServiceExchange = await hre.ethers.getContractFactory("ServiceExchange");
  const serviceExchange = await ServiceExchange.deploy();

  await serviceExchange.waitForDeployment();
  const address = await serviceExchange.getAddress();

  console.log("\nКонтракт успешно задеплоен!");
  console.log("Адрес контракта:", address);
  console.log("\nCONTRACT_ADDRESS=" + address);
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });

