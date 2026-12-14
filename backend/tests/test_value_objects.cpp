#include <gtest/gtest.h>
#include <string>
#include <stdexcept>

#include "domain/value_objects.hpp"

using namespace delala::domain;

TEST(ValueObjectTest, Email_ValidEmails) {
    std::vector<std::string> validEmails = {
        "test@example.com",
        "user.name@domain.org",
        "user+tag@example.co.uk",
        "user123@test-domain.com",
        "a@b.co"
    };

    for (const auto& email : validEmails) {
        EXPECT_NO_THROW(Email e(email));
        Email e(email);
        EXPECT_EQ(e.value(), email);
    }
}

TEST(ValueObjectTest, Email_InvalidEmails) {
    std::vector<std::string> invalidEmails = {
        "invalid",
        "@example.com",
        "test@",
        "test@.com",
        "test..test@example.com",
        "test@example",
        "",
        "test@exam ple.com",
        "test@example..com"
    };

    for (const auto& email : invalidEmails) {
        EXPECT_THROW(Email e(email), std::invalid_argument);
    }
}

TEST(ValueObjectTest, PhoneNumber_ValidEthiopianNumbers) {
    std::vector<std::string> validNumbers = {
        "+251911223344",
        "+251922334455",
        "+251933445566",
        "+251944556677",
        "+251955667788",
        "+251966778899",
        "+251977889900",
        "+251988990011",
        "+251999001122"
    };

    for (const auto& number : validNumbers) {
        EXPECT_NO_THROW(PhoneNumber p(number));
        PhoneNumber p(number);
        EXPECT_EQ(p.value(), number);
        EXPECT_TRUE(p.isValidEthiopian());
    }
}

TEST(ValueObjectTest, PhoneNumber_InvalidNumbers) {
    std::vector<std::string> invalidNumbers = {
        "251911223344",      // Missing +
        "+251811223344",     // Wrong prefix (not mobile)
        "+25191122334",      // Too short
        "+2519112233445",    // Too long
        "+25191122334a",     // Contains letter
        "+251 911 223 344",  // Contains spaces
        "+251-911-223-344",  // Contains dashes
        "",
        "+1234567890"        // Non-Ethiopian
    };

    for (const auto& number : invalidNumbers) {
        EXPECT_THROW(PhoneNumber p(number), std::invalid_argument);
    }
}

TEST(ValueObjectTest, PhoneNumber_NonEthiopianButValidFormat) {
    // Non-Ethiopian numbers should be accepted but marked as non-Ethiopian
    PhoneNumber usNumber("+15551234567");
    EXPECT_EQ(usNumber.value(), "+15551234567");
    EXPECT_FALSE(usNumber.isValidEthiopian());
}

TEST(ValueObjectTest, Password_ValidPasswords) {
    std::vector<std::string> validPasswords = {
        "SecurePass123",
        "MyStr0ngP@ss",
        "Complex.Pass1",
        "LongEnoughPass123",
        "UPPERlower123!",
        "Special@#$%^&*1"
    };

    for (const auto& password : validPasswords) {
        EXPECT_NO_THROW(Password p(password));
        Password p(password);
        EXPECT_EQ(p.value(), password);
        EXPECT_TRUE(p.isStrong());
    }
}

TEST(ValueObjectTest, Password_WeakPasswords) {
    std::vector<std::string> weakPasswords = {
        "short",           // Too short
        "nouppercase123",  // No uppercase
        "NOLOWERCASE123",  // No lowercase
        "NoNumbers",       // No numbers
        "NoSpecial123",    // No special char (depending on policy)
        "aaaaaaaaaa",      // All same char
        "12345678",        // Only numbers
        "Password",        // Common password
        ""                 // Empty
    };

    for (const auto& password : weakPasswords) {
        // Should still create but mark as not strong
        EXPECT_NO_THROW(Password p(password));
        Password p(password);
        EXPECT_FALSE(p.isStrong());
    }
}

TEST(ValueObjectTest, Money_CentsOperations) {
    Money m1(100000); // 1,000.00 ETB
    Money m2(50000);  // 500.00 ETB

    // Addition
    Money sum = m1 + m2;
    EXPECT_EQ(sum.cents(), 150000);

    // Subtraction
    Money diff = m1 - m2;
    EXPECT_EQ(diff.cents(), 50000);

    // Multiplication
    Money multiplied = m1 * 2;
    EXPECT_EQ(multiplied.cents(), 200000);

    // Division
    Money divided = m1 / 2;
    EXPECT_EQ(divided.cents(), 50000);

    // Comparison
    EXPECT_TRUE(m1 > m2);
    EXPECT_TRUE(m2 < m1);
    EXPECT_TRUE(m1 == Money(100000));
    EXPECT_TRUE(m1 != m2);
}

TEST(ValueObjectTest, Money_Formatting) {
    Money m1(150000000); // 1,500,000.00 ETB
    Money m2(50000);     // 500.00 ETB
    Money m3(99);        // 0.99 ETB
    Money m4(0);         // 0.00 ETB
    Money m5(-1000);     // -10.00 ETB

    EXPECT_EQ(m1.formatETB(), "1,500,000.00 ETB");
    EXPECT_EQ(m2.formatETB(), "500.00 ETB");
    EXPECT_EQ(m3.formatETB(), "0.99 ETB");
    EXPECT_EQ(m4.formatETB(), "0.00 ETB");
    EXPECT_EQ(m5.formatETB(), "-10.00 ETB");
}

TEST(ValueObjectTest, Money_FromETB) {
    Money m1 = Money::fromETB(1500000.00);
    EXPECT_EQ(m1.cents(), 150000000);

    Money m2 = Money::fromETB(500.50);
    EXPECT_EQ(m2.cents(), 50050);

    Money m3 = Money::fromETB(0.99);
    EXPECT_EQ(m3.cents(), 99);
}

TEST(ValueObjectTest, Address_ValidAddresses) {
    std::vector<std::string> validAddresses = {
        "Bole Road, Near Edna Mall",
        "Meskel Flower Road, Behind Hilton",
        "CMC Road, Around Michael Area",
        "123 Main Street, Addis Ababa",
        "Kirkos Subcity, Woreda 05, House No 123"
    };

    for (const auto& addr : validAddresses) {
        EXPECT_NO_THROW(Address a(addr));
        Address a(addr);
        EXPECT_EQ(a.value(), addr);
    }
}

TEST(ValueObjectTest, Address_InvalidAddresses) {
    std::vector<std::string> invalidAddresses = {
        "",           // Empty
        "  ",         // Whitespace only
        "A",          // Too short
        std::string(501, 'A') // Too long
    };

    for (const auto& addr : invalidAddresses) {
        EXPECT_THROW(Address a(addr), std::invalid_argument);
    }
}

TEST(ValueObjectTest, Coordinates_ValidCoordinates) {
    // Addis Ababa coordinates
    Coordinates addis(9.03, 38.74);
    EXPECT_EQ(addis.latitude(), 9.03);
    EXPECT_EQ(addis.longitude(), 38.74);
    EXPECT_TRUE(addis.isValid());

    // Edge cases
    Coordinates equator(0.0, 0.0);
    EXPECT_TRUE(equator.isValid());

    Coordinates poles(90.0, 0.0);
    EXPECT_TRUE(poles.isValid());

    Coordinates antimeridian(0.0, 180.0);
    EXPECT_TRUE(antimeridian.isValid());
}

TEST(ValueObjectTest, Coordinates_InvalidCoordinates) {
    // Invalid latitude
    EXPECT_THROW(Coordinates c(91.0, 0.0), std::invalid_argument);
    EXPECT_THROW(Coordinates c(-91.0, 0.0), std::invalid_argument);

    // Invalid longitude
    EXPECT_THROW(Coordinates c(0.0, 181.0), std::invalid_argument);
    EXPECT_THROW(Coordinates c(0.0, -181.0), std::invalid_argument);
}

TEST(ValueObjectTest, Coordinates_DistanceCalculation) {
    // Addis Ababa to Bole Airport (approx 7km)
    Coordinates addis(9.03, 38.74);
    Coordinates boleAirport(8.98, 38.80);

    double distance = addis.distanceTo(boleAirport);
    // Should be approximately 7-8 km
    EXPECT_GT(distance, 6.0);
    EXPECT_LT(distance, 10.0);
}

TEST(ValueObjectTest, PropertyArea_ValidAreas) {
    PropertyArea a1(150.5);
    EXPECT_EQ(a1.sqm(), 150.5);
    EXPECT_EQ(a1.format(), "150.5 sqm");

    PropertyArea a2(0);
    EXPECT_EQ(a2.sqm(), 0);
    EXPECT_EQ(a2.format(), "0 sqm");

    PropertyArea a3(10000.0);
    EXPECT_EQ(a3.sqm(), 10000.0);
}

TEST(ValueObjectTest, PropertyArea_InvalidAreas) {
    EXPECT_THROW(PropertyArea a(-1.0), std::invalid_argument);
    EXPECT_THROW(PropertyArea a(100000.0), std::invalid_argument); // Too large
}