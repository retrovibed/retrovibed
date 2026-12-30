// This is a generated file - do not edit.
//
// Generated from ddisc/ddisc.discovery.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import '../media/media.pb.dart' as $1;
import '../meta/meta.search.pb.dart' as $0;
import 'ddisc.discovery.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'ddisc.discovery.pbenum.dart';

class Discovery extends $pb.GeneratedMessage {
  factory Discovery({
    $core.String? id,
    $core.List<$core.int>? infohash,
    $core.int? attempts,
    $core.String? nextCheck,
    $core.String? createdAt,
    $core.String? updatedAt,
    $core.String? title,
    $core.String? description,
    $core.int? health,
    $fixnum.Int64? bytes,
    $core.int? policyRank,
    $core.String? knownMediaId,
    $core.String? source,
    $core.String? uri,
    AcquisitionState? acquisitionState,
    $core.String? mimetype,
  }) {
    final result = Discovery._();
    if (id != null) result.id = id;
    if (infohash != null) result.infohash = infohash;
    if (attempts != null) result.attempts = attempts;
    if (nextCheck != null) result.nextCheck = nextCheck;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (title != null) result.title = title;
    if (description != null) result.description = description;
    if (health != null) result.health = health;
    if (bytes != null) result.bytes = bytes;
    if (policyRank != null) result.policyRank = policyRank;
    if (knownMediaId != null) result.knownMediaId = knownMediaId;
    if (source != null) result.source = source;
    if (uri != null) result.uri = uri;
    if (acquisitionState != null) result.acquisitionState = acquisitionState;
    if (mimetype != null) result.mimetype = mimetype;
    return result;
  }

  Discovery._();

  factory Discovery.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Discovery()..mergeFromBuffer(data, registry);
  factory Discovery.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Discovery()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Discovery',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: Discovery.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'infohash', $pb.PbFieldType.OY)
    ..aI(3, _omitFieldNames ? '' : 'attempts', fieldType: $pb.PbFieldType.OU3)
    ..aOS(4, _omitFieldNames ? '' : 'next_check')
    ..aOS(5, _omitFieldNames ? '' : 'created_at')
    ..aOS(6, _omitFieldNames ? '' : 'updated_at')
    ..aOS(7, _omitFieldNames ? '' : 'title')
    ..aOS(8, _omitFieldNames ? '' : 'description')
    ..aI(9, _omitFieldNames ? '' : 'health', fieldType: $pb.PbFieldType.OU3)
    ..a<$fixnum.Int64>(10, _omitFieldNames ? '' : 'bytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aI(11, _omitFieldNames ? '' : 'policy_rank',
        fieldType: $pb.PbFieldType.OU3)
    ..aOS(12, _omitFieldNames ? '' : 'known_media_id')
    ..aOS(13, _omitFieldNames ? '' : 'source')
    ..aOS(14, _omitFieldNames ? '' : 'uri')
    ..aE<AcquisitionState>(15, _omitFieldNames ? '' : 'acquisition_state',
        enumValues: AcquisitionState.values)
    ..aOS(16, _omitFieldNames ? '' : 'mimetype')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Discovery clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Discovery copyWith(void Function(Discovery) updates) =>
      super.copyWith((message) => updates(message as Discovery)) as Discovery;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Discovery() / Discovery.new instead')
  static Discovery create() => Discovery._();
  static $pb.GeneratedMessage $_createMessage() => Discovery._();
  @$core.override
  Discovery createEmptyInstance() => Discovery._();
  @$core.pragma('dart2js:noInline')
  static Discovery getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Discovery>(Discovery.$_createMessage);
  static Discovery? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.List<$core.int> get infohash => $_getN(1);
  @$pb.TagNumber(2)
  set infohash($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasInfohash() => $_has(1);
  @$pb.TagNumber(2)
  void clearInfohash() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get attempts => $_getIZ(2);
  @$pb.TagNumber(3)
  set attempts($core.int value) => $_setUnsignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAttempts() => $_has(2);
  @$pb.TagNumber(3)
  void clearAttempts() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get nextCheck => $_getSZ(3);
  @$pb.TagNumber(4)
  set nextCheck($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasNextCheck() => $_has(3);
  @$pb.TagNumber(4)
  void clearNextCheck() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get createdAt => $_getSZ(4);
  @$pb.TagNumber(5)
  set createdAt($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCreatedAt() => $_has(4);
  @$pb.TagNumber(5)
  void clearCreatedAt() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get updatedAt => $_getSZ(5);
  @$pb.TagNumber(6)
  set updatedAt($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasUpdatedAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearUpdatedAt() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get title => $_getSZ(6);
  @$pb.TagNumber(7)
  set title($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasTitle() => $_has(6);
  @$pb.TagNumber(7)
  void clearTitle() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get description => $_getSZ(7);
  @$pb.TagNumber(8)
  set description($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasDescription() => $_has(7);
  @$pb.TagNumber(8)
  void clearDescription() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get health => $_getIZ(8);
  @$pb.TagNumber(9)
  set health($core.int value) => $_setUnsignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasHealth() => $_has(8);
  @$pb.TagNumber(9)
  void clearHealth() => $_clearField(9);

  @$pb.TagNumber(10)
  $fixnum.Int64 get bytes => $_getI64(9);
  @$pb.TagNumber(10)
  set bytes($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasBytes() => $_has(9);
  @$pb.TagNumber(10)
  void clearBytes() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.int get policyRank => $_getIZ(10);
  @$pb.TagNumber(11)
  set policyRank($core.int value) => $_setUnsignedInt32(10, value);
  @$pb.TagNumber(11)
  $core.bool hasPolicyRank() => $_has(10);
  @$pb.TagNumber(11)
  void clearPolicyRank() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get knownMediaId => $_getSZ(11);
  @$pb.TagNumber(12)
  set knownMediaId($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasKnownMediaId() => $_has(11);
  @$pb.TagNumber(12)
  void clearKnownMediaId() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get source => $_getSZ(12);
  @$pb.TagNumber(13)
  set source($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasSource() => $_has(12);
  @$pb.TagNumber(13)
  void clearSource() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get uri => $_getSZ(13);
  @$pb.TagNumber(14)
  set uri($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasUri() => $_has(13);
  @$pb.TagNumber(14)
  void clearUri() => $_clearField(14);

  @$pb.TagNumber(15)
  AcquisitionState get acquisitionState => $_getN(14);
  @$pb.TagNumber(15)
  set acquisitionState(AcquisitionState value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasAcquisitionState() => $_has(14);
  @$pb.TagNumber(15)
  void clearAcquisitionState() => $_clearField(15);

  /// mimetype of the content the uri resolves to.
  @$pb.TagNumber(16)
  $core.String get mimetype => $_getSZ(15);
  @$pb.TagNumber(16)
  set mimetype($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasMimetype() => $_has(15);
  @$pb.TagNumber(16)
  void clearMimetype() => $_clearField(16);
}

class DiscoverySearchRequest extends $pb.GeneratedMessage {
  factory DiscoverySearchRequest({
    $0.DateRange? nextCheck,
    $core.Iterable<$core.String>? id,
    $fixnum.Int64? attemptsMin,
    $fixnum.Int64? attemptsMax,
    $fixnum.Int64? offset,
    $fixnum.Int64? limit,
  }) {
    final result = DiscoverySearchRequest._();
    if (nextCheck != null) result.nextCheck = nextCheck;
    if (id != null) result.id.addAll(id);
    if (attemptsMin != null) result.attemptsMin = attemptsMin;
    if (attemptsMax != null) result.attemptsMax = attemptsMax;
    if (offset != null) result.offset = offset;
    if (limit != null) result.limit = limit;
    return result;
  }

  DiscoverySearchRequest._();

  factory DiscoverySearchRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoverySearchRequest()..mergeFromBuffer(data, registry);
  factory DiscoverySearchRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoverySearchRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscoverySearchRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: DiscoverySearchRequest.$_createMessage)
    ..aOM<$0.DateRange>(1, _omitFieldNames ? '' : 'next_check',
        subBuilder: $0.DateRange.$_createMessage)
    ..pPS(2, _omitFieldNames ? '' : 'id')
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'attempts_min', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'attempts_max', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$fixnum.Int64>(
        1000, _omitFieldNames ? '' : 'offset', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$fixnum.Int64>(
        1001, _omitFieldNames ? '' : 'limit', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoverySearchRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoverySearchRequest copyWith(
          void Function(DiscoverySearchRequest) updates) =>
      super.copyWith((message) => updates(message as DiscoverySearchRequest))
          as DiscoverySearchRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscoverySearchRequest() / DiscoverySearchRequest.new instead')
  static DiscoverySearchRequest create() => DiscoverySearchRequest._();
  static $pb.GeneratedMessage $_createMessage() => DiscoverySearchRequest._();
  @$core.override
  DiscoverySearchRequest createEmptyInstance() => DiscoverySearchRequest._();
  @$core.pragma('dart2js:noInline')
  static DiscoverySearchRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscoverySearchRequest>(
          DiscoverySearchRequest.$_createMessage);
  static DiscoverySearchRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $0.DateRange get nextCheck => $_getN(0);
  @$pb.TagNumber(1)
  set nextCheck($0.DateRange value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasNextCheck() => $_has(0);
  @$pb.TagNumber(1)
  void clearNextCheck() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.DateRange ensureNextCheck() => $_ensure(0);

  @$pb.TagNumber(2)
  $pb.PbList<$core.String> get id => $_getList(1);

  @$pb.TagNumber(3)
  $fixnum.Int64 get attemptsMin => $_getI64(2);
  @$pb.TagNumber(3)
  set attemptsMin($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAttemptsMin() => $_has(2);
  @$pb.TagNumber(3)
  void clearAttemptsMin() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get attemptsMax => $_getI64(3);
  @$pb.TagNumber(4)
  set attemptsMax($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAttemptsMax() => $_has(3);
  @$pb.TagNumber(4)
  void clearAttemptsMax() => $_clearField(4);

  @$pb.TagNumber(1000)
  $fixnum.Int64 get offset => $_getI64(4);
  @$pb.TagNumber(1000)
  set offset($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(1000)
  $core.bool hasOffset() => $_has(4);
  @$pb.TagNumber(1000)
  void clearOffset() => $_clearField(1000);

  @$pb.TagNumber(1001)
  $fixnum.Int64 get limit => $_getI64(5);
  @$pb.TagNumber(1001)
  set limit($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(1001)
  $core.bool hasLimit() => $_has(5);
  @$pb.TagNumber(1001)
  void clearLimit() => $_clearField(1001);
}

class DiscoverySearchResponse extends $pb.GeneratedMessage {
  factory DiscoverySearchResponse({
    DiscoverySearchRequest? next,
    $core.Iterable<Discovery>? items,
  }) {
    final result = DiscoverySearchResponse._();
    if (next != null) result.next = next;
    if (items != null) result.items.addAll(items);
    return result;
  }

  DiscoverySearchResponse._();

  factory DiscoverySearchResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoverySearchResponse()..mergeFromBuffer(data, registry);
  factory DiscoverySearchResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoverySearchResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscoverySearchResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: DiscoverySearchResponse.$_createMessage)
    ..aOM<DiscoverySearchRequest>(1, _omitFieldNames ? '' : 'next',
        subBuilder: DiscoverySearchRequest.$_createMessage)
    ..pPM<Discovery>(2, _omitFieldNames ? '' : 'items',
        subBuilder: Discovery.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoverySearchResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoverySearchResponse copyWith(
          void Function(DiscoverySearchResponse) updates) =>
      super.copyWith((message) => updates(message as DiscoverySearchResponse))
          as DiscoverySearchResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscoverySearchResponse() / DiscoverySearchResponse.new instead')
  static DiscoverySearchResponse create() => DiscoverySearchResponse._();
  static $pb.GeneratedMessage $_createMessage() => DiscoverySearchResponse._();
  @$core.override
  DiscoverySearchResponse createEmptyInstance() => DiscoverySearchResponse._();
  @$core.pragma('dart2js:noInline')
  static DiscoverySearchResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscoverySearchResponse>(
          DiscoverySearchResponse.$_createMessage);
  static DiscoverySearchResponse? _defaultInstance;

  @$pb.TagNumber(1)
  DiscoverySearchRequest get next => $_getN(0);
  @$pb.TagNumber(1)
  set next(DiscoverySearchRequest value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasNext() => $_has(0);
  @$pb.TagNumber(1)
  void clearNext() => $_clearField(1);
  @$pb.TagNumber(1)
  DiscoverySearchRequest ensureNext() => $_ensure(0);

  @$pb.TagNumber(2)
  $pb.PbList<Discovery> get items => $_getList(1);
}

class DiscoveryCreateRequest extends $pb.GeneratedMessage {
  factory DiscoveryCreateRequest({
    Discovery? discovery,
  }) {
    final result = DiscoveryCreateRequest._();
    if (discovery != null) result.discovery = discovery;
    return result;
  }

  DiscoveryCreateRequest._();

  factory DiscoveryCreateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryCreateRequest()..mergeFromBuffer(data, registry);
  factory DiscoveryCreateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryCreateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscoveryCreateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: DiscoveryCreateRequest.$_createMessage)
    ..aOM<Discovery>(1, _omitFieldNames ? '' : 'discovery',
        subBuilder: Discovery.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryCreateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryCreateRequest copyWith(
          void Function(DiscoveryCreateRequest) updates) =>
      super.copyWith((message) => updates(message as DiscoveryCreateRequest))
          as DiscoveryCreateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscoveryCreateRequest() / DiscoveryCreateRequest.new instead')
  static DiscoveryCreateRequest create() => DiscoveryCreateRequest._();
  static $pb.GeneratedMessage $_createMessage() => DiscoveryCreateRequest._();
  @$core.override
  DiscoveryCreateRequest createEmptyInstance() => DiscoveryCreateRequest._();
  @$core.pragma('dart2js:noInline')
  static DiscoveryCreateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscoveryCreateRequest>(
          DiscoveryCreateRequest.$_createMessage);
  static DiscoveryCreateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  Discovery get discovery => $_getN(0);
  @$pb.TagNumber(1)
  set discovery(Discovery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDiscovery() => $_has(0);
  @$pb.TagNumber(1)
  void clearDiscovery() => $_clearField(1);
  @$pb.TagNumber(1)
  Discovery ensureDiscovery() => $_ensure(0);
}

class DiscoveryCreateResponse extends $pb.GeneratedMessage {
  factory DiscoveryCreateResponse({
    Discovery? discovery,
  }) {
    final result = DiscoveryCreateResponse._();
    if (discovery != null) result.discovery = discovery;
    return result;
  }

  DiscoveryCreateResponse._();

  factory DiscoveryCreateResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryCreateResponse()..mergeFromBuffer(data, registry);
  factory DiscoveryCreateResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryCreateResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscoveryCreateResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: DiscoveryCreateResponse.$_createMessage)
    ..aOM<Discovery>(1, _omitFieldNames ? '' : 'discovery',
        subBuilder: Discovery.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryCreateResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryCreateResponse copyWith(
          void Function(DiscoveryCreateResponse) updates) =>
      super.copyWith((message) => updates(message as DiscoveryCreateResponse))
          as DiscoveryCreateResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscoveryCreateResponse() / DiscoveryCreateResponse.new instead')
  static DiscoveryCreateResponse create() => DiscoveryCreateResponse._();
  static $pb.GeneratedMessage $_createMessage() => DiscoveryCreateResponse._();
  @$core.override
  DiscoveryCreateResponse createEmptyInstance() => DiscoveryCreateResponse._();
  @$core.pragma('dart2js:noInline')
  static DiscoveryCreateResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscoveryCreateResponse>(
          DiscoveryCreateResponse.$_createMessage);
  static DiscoveryCreateResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Discovery get discovery => $_getN(0);
  @$pb.TagNumber(1)
  set discovery(Discovery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDiscovery() => $_has(0);
  @$pb.TagNumber(1)
  void clearDiscovery() => $_clearField(1);
  @$pb.TagNumber(1)
  Discovery ensureDiscovery() => $_ensure(0);
}

class DiscoveryDownloadRequest extends $pb.GeneratedMessage {
  factory DiscoveryDownloadRequest({
    Discovery? discovery,
    $core.bool? autodownload,
  }) {
    final result = DiscoveryDownloadRequest._();
    if (discovery != null) result.discovery = discovery;
    if (autodownload != null) result.autodownload = autodownload;
    return result;
  }

  DiscoveryDownloadRequest._();

  factory DiscoveryDownloadRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryDownloadRequest()..mergeFromBuffer(data, registry);
  factory DiscoveryDownloadRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryDownloadRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscoveryDownloadRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: DiscoveryDownloadRequest.$_createMessage)
    ..aOM<Discovery>(1, _omitFieldNames ? '' : 'discovery',
        subBuilder: Discovery.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'autodownload')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryDownloadRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryDownloadRequest copyWith(
          void Function(DiscoveryDownloadRequest) updates) =>
      super.copyWith((message) => updates(message as DiscoveryDownloadRequest))
          as DiscoveryDownloadRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscoveryDownloadRequest() / DiscoveryDownloadRequest.new instead')
  static DiscoveryDownloadRequest create() => DiscoveryDownloadRequest._();
  static $pb.GeneratedMessage $_createMessage() => DiscoveryDownloadRequest._();
  @$core.override
  DiscoveryDownloadRequest createEmptyInstance() =>
      DiscoveryDownloadRequest._();
  @$core.pragma('dart2js:noInline')
  static DiscoveryDownloadRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscoveryDownloadRequest>(
          DiscoveryDownloadRequest.$_createMessage);
  static DiscoveryDownloadRequest? _defaultInstance;

  @$pb.TagNumber(1)
  Discovery get discovery => $_getN(0);
  @$pb.TagNumber(1)
  set discovery(Discovery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDiscovery() => $_has(0);
  @$pb.TagNumber(1)
  void clearDiscovery() => $_clearField(1);
  @$pb.TagNumber(1)
  Discovery ensureDiscovery() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.bool get autodownload => $_getBF(1);
  @$pb.TagNumber(2)
  set autodownload($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAutodownload() => $_has(1);
  @$pb.TagNumber(2)
  void clearAutodownload() => $_clearField(2);
}

class DiscoveryDownloadResponse extends $pb.GeneratedMessage {
  factory DiscoveryDownloadResponse({
    Discovery? discovery,
    $1.Download? download,
  }) {
    final result = DiscoveryDownloadResponse._();
    if (discovery != null) result.discovery = discovery;
    if (download != null) result.download = download;
    return result;
  }

  DiscoveryDownloadResponse._();

  factory DiscoveryDownloadResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryDownloadResponse()..mergeFromBuffer(data, registry);
  factory DiscoveryDownloadResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryDownloadResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscoveryDownloadResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: DiscoveryDownloadResponse.$_createMessage)
    ..aOM<Discovery>(1, _omitFieldNames ? '' : 'discovery',
        subBuilder: Discovery.$_createMessage)
    ..aOM<$1.Download>(2, _omitFieldNames ? '' : 'download',
        subBuilder: $1.Download.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryDownloadResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryDownloadResponse copyWith(
          void Function(DiscoveryDownloadResponse) updates) =>
      super.copyWith((message) => updates(message as DiscoveryDownloadResponse))
          as DiscoveryDownloadResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscoveryDownloadResponse() / DiscoveryDownloadResponse.new instead')
  static DiscoveryDownloadResponse create() => DiscoveryDownloadResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DiscoveryDownloadResponse._();
  @$core.override
  DiscoveryDownloadResponse createEmptyInstance() =>
      DiscoveryDownloadResponse._();
  @$core.pragma('dart2js:noInline')
  static DiscoveryDownloadResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscoveryDownloadResponse>(
          DiscoveryDownloadResponse.$_createMessage);
  static DiscoveryDownloadResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Discovery get discovery => $_getN(0);
  @$pb.TagNumber(1)
  set discovery(Discovery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDiscovery() => $_has(0);
  @$pb.TagNumber(1)
  void clearDiscovery() => $_clearField(1);
  @$pb.TagNumber(1)
  Discovery ensureDiscovery() => $_ensure(0);

  /// the download of the discovery. torrents are identified by their torrent, http downloads by the discovery.
  @$pb.TagNumber(2)
  $1.Download get download => $_getN(1);
  @$pb.TagNumber(2)
  set download($1.Download value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasDownload() => $_has(1);
  @$pb.TagNumber(2)
  void clearDownload() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.Download ensureDownload() => $_ensure(1);
}

class DiscoveryDeleteRequest extends $pb.GeneratedMessage {
  factory DiscoveryDeleteRequest() => DiscoveryDeleteRequest._();

  DiscoveryDeleteRequest._();

  factory DiscoveryDeleteRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryDeleteRequest()..mergeFromBuffer(data, registry);
  factory DiscoveryDeleteRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryDeleteRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscoveryDeleteRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: DiscoveryDeleteRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryDeleteRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryDeleteRequest copyWith(
          void Function(DiscoveryDeleteRequest) updates) =>
      super.copyWith((message) => updates(message as DiscoveryDeleteRequest))
          as DiscoveryDeleteRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscoveryDeleteRequest() / DiscoveryDeleteRequest.new instead')
  static DiscoveryDeleteRequest create() => DiscoveryDeleteRequest._();
  static $pb.GeneratedMessage $_createMessage() => DiscoveryDeleteRequest._();
  @$core.override
  DiscoveryDeleteRequest createEmptyInstance() => DiscoveryDeleteRequest._();
  @$core.pragma('dart2js:noInline')
  static DiscoveryDeleteRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscoveryDeleteRequest>(
          DiscoveryDeleteRequest.$_createMessage);
  static DiscoveryDeleteRequest? _defaultInstance;
}

class DiscoveryDeleteResponse extends $pb.GeneratedMessage {
  factory DiscoveryDeleteResponse({
    Discovery? discovery,
  }) {
    final result = DiscoveryDeleteResponse._();
    if (discovery != null) result.discovery = discovery;
    return result;
  }

  DiscoveryDeleteResponse._();

  factory DiscoveryDeleteResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryDeleteResponse()..mergeFromBuffer(data, registry);
  factory DiscoveryDeleteResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscoveryDeleteResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscoveryDeleteResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'ddisc'),
      createEmptyInstance: DiscoveryDeleteResponse.$_createMessage)
    ..aOM<Discovery>(1, _omitFieldNames ? '' : 'discovery',
        subBuilder: Discovery.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryDeleteResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscoveryDeleteResponse copyWith(
          void Function(DiscoveryDeleteResponse) updates) =>
      super.copyWith((message) => updates(message as DiscoveryDeleteResponse))
          as DiscoveryDeleteResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscoveryDeleteResponse() / DiscoveryDeleteResponse.new instead')
  static DiscoveryDeleteResponse create() => DiscoveryDeleteResponse._();
  static $pb.GeneratedMessage $_createMessage() => DiscoveryDeleteResponse._();
  @$core.override
  DiscoveryDeleteResponse createEmptyInstance() => DiscoveryDeleteResponse._();
  @$core.pragma('dart2js:noInline')
  static DiscoveryDeleteResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscoveryDeleteResponse>(
          DiscoveryDeleteResponse.$_createMessage);
  static DiscoveryDeleteResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Discovery get discovery => $_getN(0);
  @$pb.TagNumber(1)
  set discovery(Discovery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDiscovery() => $_has(0);
  @$pb.TagNumber(1)
  void clearDiscovery() => $_clearField(1);
  @$pb.TagNumber(1)
  Discovery ensureDiscovery() => $_ensure(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
