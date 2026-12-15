import 'package:faker/faker.dart';
import 'package:fixnum/fixnum.dart' as big;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/mimex.dart' as mimex;

class UUID {
  Int(int v) => uuidx.withSuffix(v);
  random() => uuidx.random();
}

class BigInt {
  big.Int64 fixed(int v) {
    return big.Int64(v);
  }

  big.Int64 random({int min = 0, int max = 4294967296}) {
    return big.Int64(faker.randomGenerator.integer(max, min: min));
  }
}

class Mimex {
  random() => faker.randomGenerator.element([
    ...mimex.videos,
    ...mimex.audios,
    ...mimex.images,
  ]);
}

extension FakerExtras on Faker {
  BigInt get int64 => BigInt();
  UUID get uuid => UUID();
  Mimex get mimex => Mimex();
}
