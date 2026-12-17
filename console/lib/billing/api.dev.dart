import 'dart:async';

import 'package:faker/faker.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.dart';

// data builders. kept apart from the api fakes below because those share names
// with the real api (lookup, create, ...) and would shadow them.
class data {
  static Billing billing({String? planId}) {
    return Billing(
      customerId: faker.guid.guid(),
      planId: planId ?? "",
      subscriptionId: faker.guid.guid(),
    );
  }
}

Future<BillingLookupResponse> lookup({List<httpx.Option> options = const []}) {
  return Future.syncValue(BillingLookupResponse(billing: data.billing()));
}

FnBillingLookup lookupLoading(Future<BillingLookupResponse> pending) {
  return ({options = const []}) => pending;
}

FnBillingLookup lookupFailure(Object cause) {
  return ({options = const []}) => Future.error(cause);
}

Future<BillingCreateResponse> create({List<httpx.Option> options = const []}) {
  return Future.syncValue(BillingCreateResponse(billing: data.billing()));
}

Future<BillingSessionResponse> session(String plan, {List<httpx.Option> options = const []}) {
  return Future.syncValue(BillingSessionResponse(redirect: "https://example.invalid/session"));
}

Future<BillingPlansResponse> plans({List<httpx.Option> options = const []}) {
  return Future.syncValue(BillingPlansResponse(plans: []));
}

Future<AttributionTokenResponse> attribution({List<httpx.Option> options = const []}) {
  return Future.syncValue(AttributionTokenResponse(token: faker.guid.guid()));
}

Future<AttributionConsumeResponse> consumeAttribution(String token, {List<httpx.Option> options = const []}) {
  return Future.syncValue(AttributionConsumeResponse());
}

Future<void> delete({List<httpx.Option> options = const []}) {
  return Future.syncValue(null);
}

Future<BillingSubscribeResponse> subscribe(String plan) {
  return Future.syncValue(BillingSubscribeResponse(billing: data.billing(planId: plan)));
}
