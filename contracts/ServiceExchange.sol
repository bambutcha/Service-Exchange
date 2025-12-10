// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract ServiceExchange is ERC20 {
    address public owner;

    // РЕГИСТРАЦИЯ И АВТОРИЗАЦИЯ
    struct User {
        bool isRegistered;
        string username;
        bytes32 passwordHash;
        uint256 registeredAt;
        bool isLoggedIn;
    }

    mapping(address => User) public users;
    mapping(string => address) public usernameToAddress; // username -> address
    
    event UserRegistered(address indexed userAddress, string username);
    event UserLoggedIn(address indexed userAddress, string username);
    event UserLoggedOut(address indexed userAddress);

    modifier onlyRegistered() {
        require(users[msg.sender].isRegistered, "User not registered");
        _;
    }

    modifier onlyLoggedIn() {
        require(users[msg.sender].isLoggedIn, "User not logged in");
        _;
    }

    // === СЕРВИСЫ ===
    enum Status { Available, InProgress, Completed, Paid }

    struct Service {
        uint256 id;
        string description;
        address provider;
        address client;
        uint256 price;
        Status status;
        uint256 createdAt;
    }

    uint256 public nextId = 1;
    mapping(uint256 => Service) public services;

    event ServicePosted(uint256 id, address provider, string description, uint256 price);
    event OrderStarted(uint256 id, address client);
    event WorkCompleted(uint256 id, address provider);
    event PaymentMade(uint256 id, address client, address provider, uint256 amount);

    constructor() ERC20("ServiceToken", "SVC") {
        owner = msg.sender;
        
        // Владелец автоматически зарегистрирован и залогинен
        users[owner] = User({
            isRegistered: true,
            username: "Admin",
            passwordHash: keccak256(abi.encodePacked("admin123")),
            registeredAt: block.timestamp,
            isLoggedIn: true
        });
        usernameToAddress["Admin"] = owner;
    }

    // ФУНКЦИИ РЕГИСТРАЦИИ И АВТОРИЗАЦИИ
    
    // Регистрация: username + password
    function register(string memory _username, string memory _password) public {
        require(!users[msg.sender].isRegistered, "Already registered");
        require(bytes(_username).length > 0, "Username required");
        require(bytes(_username).length <= 32, "Username too long");
        require(bytes(_password).length >= 6, "Password too short (min 6 chars)");
        require(usernameToAddress[_username] == address(0), "Username already taken");
        
        bytes32 passwordHash = keccak256(abi.encodePacked(_password));
        
        users[msg.sender] = User({
            isRegistered: true,
            username: _username,
            passwordHash: passwordHash,
            registeredAt: block.timestamp,
            isLoggedIn: false
        });
        
        usernameToAddress[_username] = msg.sender;
        
        emit UserRegistered(msg.sender, _username);
    }

    // Вход: username + password
    function login(string memory _username, string memory _password) public {
        address userAddress = usernameToAddress[_username];
        require(userAddress != address(0), "User not found");
        require(userAddress == msg.sender, "Wrong account");
        
        User storage user = users[msg.sender];
        require(user.isRegistered, "User not registered");
        
        bytes32 passwordHash = keccak256(abi.encodePacked(_password));
        require(user.passwordHash == passwordHash, "Wrong password");
        
        user.isLoggedIn = true;
        emit UserLoggedIn(msg.sender, _username);
    }

    // Выход
    function logout() public onlyRegistered {
        users[msg.sender].isLoggedIn = false;
        emit UserLoggedOut(msg.sender);
    }

    // Проверить статус пользователя
    function getMyStatus() public view returns (
        bool isRegistered,
        bool isLoggedIn,
        string memory username,
        uint256 balance
    ) {
        User storage user = users[msg.sender];
        return (
            user.isRegistered,
            user.isLoggedIn,
            user.username,
            balanceOf(msg.sender)
        );
    }

    // Проверить по username
    function getUserByUsername(string memory _username) public view returns (
        address userAddress,
        bool isRegistered,
        uint256 registeredAt
    ) {
        address addr = usernameToAddress[_username];
        if (addr != address(0)) {
            User storage user = users[addr];
            return (addr, user.isRegistered, user.registeredAt);
        }
        return (address(0), false, 0);
    }

    // === ТОКЕНЫ ===
    
    function giveTokens(address to, uint256 amount) public {
        require(msg.sender == owner, "Only owner");
        require(users[to].isRegistered, "Recipient not registered");
        _mint(to, amount);
    }

    // === ФУНКЦИИ СЕРВИСОВ (требуют авторизации) ===

    // 1. Исполнитель публикует услугу
    function postService(string memory _description, uint256 _price) 
        public 
        onlyRegistered 
        onlyLoggedIn 
    {
        require(bytes(_description).length > 0, "Description required");
        require(_price > 0, "Price must be > 0");

        services[nextId] = Service({
            id: nextId,
            description: _description,
            provider: msg.sender,
            client: address(0),
            price: _price,
            status: Status.Available,
            createdAt: block.timestamp
        });

        emit ServicePosted(nextId, msg.sender, _description, _price);
        nextId++;
    }

    // 2. Клиент берёт услугу в работу
    function startOrder(uint256 _serviceId) 
        public 
        onlyRegistered 
        onlyLoggedIn 
    {
        Service storage s = services[_serviceId];
        require(s.id != 0, "Service not found");
        require(s.status == Status.Available, "Not available");
        require(msg.sender != s.provider, "Can't order your own service");

        s.client = msg.sender;
        s.status = Status.InProgress;
        emit OrderStarted(_serviceId, msg.sender);
    }

    // 3. Исполнитель завершает работу
    function completeWork(uint256 _serviceId) 
        public 
        onlyRegistered 
        onlyLoggedIn 
    {
        Service storage s = services[_serviceId];
        require(s.id != 0, "Service not found");
        require(s.status == Status.InProgress, "Not in progress");
        require(msg.sender == s.provider, "Only provider");

        s.status = Status.Completed;
        emit WorkCompleted(_serviceId, msg.sender);
    }

    // 4. Клиент подтверждает и платит
    function confirmAndPay(uint256 _serviceId) 
        public 
        onlyRegistered 
        onlyLoggedIn 
    {
        Service storage s = services[_serviceId];
        require(s.id != 0, "Service not found");
        require(s.status == Status.Completed, "Work not completed");
        require(msg.sender == s.client, "Only client can pay");

        require(transfer(s.provider, s.price), "Transfer failed");

        s.status = Status.Paid;
        emit PaymentMade(_serviceId, s.client, s.provider, s.price);
    }

    // === ИСТОРИЯ И ПРОСМОТР ===
    
    // Получить все доступные услуги
    function getAvailableServices() public view returns (uint256[] memory) {
        uint256 count = 0;
        for (uint256 i = 1; i < nextId; i++) {
            if (services[i].status == Status.Available) {
                count++;
            }
        }
        
        uint256[] memory result = new uint256[](count);
        uint256 index = 0;
        for (uint256 i = 1; i < nextId; i++) {
            if (services[i].status == Status.Available) {
                result[index] = i;
                index++;
            }
        }
        return result;
    }
    
    // Получить мои услуги (как исполнитель)
    function getMyServices() public view returns (uint256[] memory) {
        uint256 count = 0;
        for (uint256 i = 1; i < nextId; i++) {
            if (services[i].provider == msg.sender) {
                count++;
            }
        }
        
        uint256[] memory result = new uint256[](count);
        uint256 index = 0;
        for (uint256 i = 1; i < nextId; i++) {
            if (services[i].provider == msg.sender) {
                result[index] = i;
                index++;
            }
        }
        return result;
    }
    
    // Получить мои заказы (как клиент)
    function getMyOrders() public view returns (uint256[] memory) {
        uint256 count = 0;
        for (uint256 i = 1; i < nextId; i++) {
            if (services[i].client == msg.sender) {
                count++;
            }
        }
        
        uint256[] memory result = new uint256[](count);
        uint256 index = 0;
        for (uint256 i = 1; i < nextId; i++) {
            if (services[i].client == msg.sender) {
                result[index] = i;
                index++;
            }
        }
        return result;
    }

    // Получить историю всех транзакций пользователя
    function getMyTransactionHistory() public view returns (
        uint256[] memory serviceIds,
        uint256[] memory amounts,
        bool[] memory isProvider
    ) {
        uint256 count = 0;
        for (uint256 i = 1; i < nextId; i++) {
            if (services[i].status == Status.Paid) {
                if (services[i].provider == msg.sender || services[i].client == msg.sender) {
                    count++;
                }
            }
        }
        
        serviceIds = new uint256[](count);
        amounts = new uint256[](count);
        isProvider = new bool[](count);
        
        uint256 index = 0;
        for (uint256 i = 1; i < nextId; i++) {
            if (services[i].status == Status.Paid) {
                if (services[i].provider == msg.sender || services[i].client == msg.sender) {
                    serviceIds[index] = i;
                    amounts[index] = services[i].price;
                    isProvider[index] = (services[i].provider == msg.sender);
                    index++;
                }
            }
        }
        
        return (serviceIds, amounts, isProvider);
    }
}