import 'package:faker/faker.dart';
import 'package:fixnum/fixnum.dart' as big;
import 'package:retrovibed/uuidx.dart' as uuidx;

class UUID {
  Int(int v) => uuidx.withSuffix(v);
}

class BigInt {
  big.Int64 fixed(int v) {
    return big.Int64(v);
  }

  big.Int64 random({int min = 0, int max = 2 ^ 63 - 1}) {
    return big.Int64(faker.randomGenerator.integer(max, min: min));
  }
}

extension FakerExtras on Faker {
  BigInt get int64 => BigInt();
  UUID get uuid => UUID();
}
