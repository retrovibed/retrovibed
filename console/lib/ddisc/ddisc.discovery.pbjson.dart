// This is a generated file - do not edit.
//
// Generated from ddisc/ddisc.discovery.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use acquisitionStateDescriptor instead')
const AcquisitionState$json = {
  '1': 'AcquisitionState',
  '2': [
    {'1': 'Unknown', '2': 0},
    {'1': 'Ephemeral', '2': 1},
    {'1': 'Available', '2': 2},
    {'1': 'Downloading', '2': 3},
    {'1': 'Completed', '2': 4},
  ],
};

/// Descriptor for `AcquisitionState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List acquisitionStateDescriptor = $convert.base64Decode(
    'ChBBY3F1aXNpdGlvblN0YXRlEgsKB1Vua25vd24QABINCglFcGhlbWVyYWwQARINCglBdmFpbG'
    'FibGUQAhIPCgtEb3dubG9hZGluZxADEg0KCUNvbXBsZXRlZBAE');

@$core.Deprecated('Use discoveryDescriptor instead')
const Discovery$json = {
  '1': 'Discovery',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'infohash', '3': 2, '4': 1, '5': 12, '10': 'infohash'},
    {'1': 'attempts', '3': 3, '4': 1, '5': 13, '10': 'attempts'},
    {'1': 'next_check', '3': 4, '4': 1, '5': 9, '10': 'next_check'},
    {'1': 'created_at', '3': 5, '4': 1, '5': 9, '10': 'created_at'},
    {'1': 'updated_at', '3': 6, '4': 1, '5': 9, '10': 'updated_at'},
    {'1': 'title', '3': 7, '4': 1, '5': 9, '10': 'title'},
    {'1': 'description', '3': 8, '4': 1, '5': 9, '10': 'description'},
    {'1': 'health', '3': 9, '4': 1, '5': 13, '10': 'health'},
    {'1': 'bytes', '3': 10, '4': 1, '5': 4, '10': 'bytes'},
    {'1': 'policy_rank', '3': 11, '4': 1, '5': 13, '10': 'policy_rank'},
    {'1': 'known_media_id', '3': 12, '4': 1, '5': 9, '10': 'known_media_id'},
    {'1': 'source', '3': 13, '4': 1, '5': 9, '10': 'source'},
    {'1': 'uri', '3': 14, '4': 1, '5': 9, '10': 'uri'},
    {
      '1': 'acquisition_state',
      '3': 15,
      '4': 1,
      '5': 14,
      '6': '.ddisc.AcquisitionState',
      '10': 'acquisition_state'
    },
    {'1': 'mimetype', '3': 16, '4': 1, '5': 9, '10': 'mimetype'},
  ],
};

/// Descriptor for `Discovery`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoveryDescriptor = $convert.base64Decode(
    'CglEaXNjb3ZlcnkSDgoCaWQYASABKAlSAmlkEhoKCGluZm9oYXNoGAIgASgMUghpbmZvaGFzaB'
    'IaCghhdHRlbXB0cxgDIAEoDVIIYXR0ZW1wdHMSHgoKbmV4dF9jaGVjaxgEIAEoCVIKbmV4dF9j'
    'aGVjaxIeCgpjcmVhdGVkX2F0GAUgASgJUgpjcmVhdGVkX2F0Eh4KCnVwZGF0ZWRfYXQYBiABKA'
    'lSCnVwZGF0ZWRfYXQSFAoFdGl0bGUYByABKAlSBXRpdGxlEiAKC2Rlc2NyaXB0aW9uGAggASgJ'
    'UgtkZXNjcmlwdGlvbhIWCgZoZWFsdGgYCSABKA1SBmhlYWx0aBIUCgVieXRlcxgKIAEoBFIFYn'
    'l0ZXMSIAoLcG9saWN5X3JhbmsYCyABKA1SC3BvbGljeV9yYW5rEiYKDmtub3duX21lZGlhX2lk'
    'GAwgASgJUg5rbm93bl9tZWRpYV9pZBIWCgZzb3VyY2UYDSABKAlSBnNvdXJjZRIQCgN1cmkYDi'
    'ABKAlSA3VyaRJFChFhY3F1aXNpdGlvbl9zdGF0ZRgPIAEoDjIXLmRkaXNjLkFjcXVpc2l0aW9u'
    'U3RhdGVSEWFjcXVpc2l0aW9uX3N0YXRlEhoKCG1pbWV0eXBlGBAgASgJUghtaW1ldHlwZQ==');

@$core.Deprecated('Use discoverySearchRequestDescriptor instead')
const DiscoverySearchRequest$json = {
  '1': 'DiscoverySearchRequest',
  '2': [
    {
      '1': 'next_check',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.meta.DateRange',
      '10': 'next_check'
    },
    {'1': 'id', '3': 2, '4': 3, '5': 9, '10': 'id'},
    {'1': 'attempts_min', '3': 3, '4': 1, '5': 4, '10': 'attempts_min'},
    {'1': 'attempts_max', '3': 4, '4': 1, '5': 4, '10': 'attempts_max'},
    {'1': 'offset', '3': 1000, '4': 1, '5': 4, '10': 'offset'},
    {'1': 'limit', '3': 1001, '4': 1, '5': 4, '10': 'limit'},
  ],
  '9': [
    {'1': 5, '2': 1000},
  ],
};

/// Descriptor for `DiscoverySearchRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoverySearchRequestDescriptor = $convert.base64Decode(
    'ChZEaXNjb3ZlcnlTZWFyY2hSZXF1ZXN0Ei8KCm5leHRfY2hlY2sYASABKAsyDy5tZXRhLkRhdG'
    'VSYW5nZVIKbmV4dF9jaGVjaxIOCgJpZBgCIAMoCVICaWQSIgoMYXR0ZW1wdHNfbWluGAMgASgE'
    'UgxhdHRlbXB0c19taW4SIgoMYXR0ZW1wdHNfbWF4GAQgASgEUgxhdHRlbXB0c19tYXgSFwoGb2'
    'Zmc2V0GOgHIAEoBFIGb2Zmc2V0EhUKBWxpbWl0GOkHIAEoBFIFbGltaXRKBQgFEOgH');

@$core.Deprecated('Use discoverySearchResponseDescriptor instead')
const DiscoverySearchResponse$json = {
  '1': 'DiscoverySearchResponse',
  '2': [
    {
      '1': 'next',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.ddisc.DiscoverySearchRequest',
      '10': 'next'
    },
    {
      '1': 'items',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.ddisc.Discovery',
      '10': 'items'
    },
  ],
};

/// Descriptor for `DiscoverySearchResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoverySearchResponseDescriptor = $convert.base64Decode(
    'ChdEaXNjb3ZlcnlTZWFyY2hSZXNwb25zZRIxCgRuZXh0GAEgASgLMh0uZGRpc2MuRGlzY292ZX'
    'J5U2VhcmNoUmVxdWVzdFIEbmV4dBImCgVpdGVtcxgCIAMoCzIQLmRkaXNjLkRpc2NvdmVyeVIF'
    'aXRlbXM=');

@$core.Deprecated('Use discoveryCreateRequestDescriptor instead')
const DiscoveryCreateRequest$json = {
  '1': 'DiscoveryCreateRequest',
  '2': [
    {
      '1': 'discovery',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.ddisc.Discovery',
      '10': 'discovery'
    },
  ],
};

/// Descriptor for `DiscoveryCreateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoveryCreateRequestDescriptor =
    $convert.base64Decode(
        'ChZEaXNjb3ZlcnlDcmVhdGVSZXF1ZXN0Ei4KCWRpc2NvdmVyeRgBIAEoCzIQLmRkaXNjLkRpc2'
        'NvdmVyeVIJZGlzY292ZXJ5');

@$core.Deprecated('Use discoveryCreateResponseDescriptor instead')
const DiscoveryCreateResponse$json = {
  '1': 'DiscoveryCreateResponse',
  '2': [
    {
      '1': 'discovery',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.ddisc.Discovery',
      '10': 'discovery'
    },
  ],
};

/// Descriptor for `DiscoveryCreateResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoveryCreateResponseDescriptor =
    $convert.base64Decode(
        'ChdEaXNjb3ZlcnlDcmVhdGVSZXNwb25zZRIuCglkaXNjb3ZlcnkYASABKAsyEC5kZGlzYy5EaX'
        'Njb3ZlcnlSCWRpc2NvdmVyeQ==');

@$core.Deprecated('Use discoveryDownloadRequestDescriptor instead')
const DiscoveryDownloadRequest$json = {
  '1': 'DiscoveryDownloadRequest',
  '2': [
    {
      '1': 'discovery',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.ddisc.Discovery',
      '10': 'discovery'
    },
    {'1': 'autodownload', '3': 2, '4': 1, '5': 8, '10': 'autodownload'},
  ],
};

/// Descriptor for `DiscoveryDownloadRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoveryDownloadRequestDescriptor = $convert.base64Decode(
    'ChhEaXNjb3ZlcnlEb3dubG9hZFJlcXVlc3QSLgoJZGlzY292ZXJ5GAEgASgLMhAuZGRpc2MuRG'
    'lzY292ZXJ5UglkaXNjb3ZlcnkSIgoMYXV0b2Rvd25sb2FkGAIgASgIUgxhdXRvZG93bmxvYWQ=');

@$core.Deprecated('Use discoveryDownloadResponseDescriptor instead')
const DiscoveryDownloadResponse$json = {
  '1': 'DiscoveryDownloadResponse',
  '2': [
    {
      '1': 'discovery',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.ddisc.Discovery',
      '10': 'discovery'
    },
    {
      '1': 'download',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.media.Download',
      '10': 'download'
    },
  ],
};

/// Descriptor for `DiscoveryDownloadResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoveryDownloadResponseDescriptor = $convert.base64Decode(
    'ChlEaXNjb3ZlcnlEb3dubG9hZFJlc3BvbnNlEi4KCWRpc2NvdmVyeRgBIAEoCzIQLmRkaXNjLk'
    'Rpc2NvdmVyeVIJZGlzY292ZXJ5EisKCGRvd25sb2FkGAIgASgLMg8ubWVkaWEuRG93bmxvYWRS'
    'CGRvd25sb2Fk');

@$core.Deprecated('Use discoveryDeleteRequestDescriptor instead')
const DiscoveryDeleteRequest$json = {
  '1': 'DiscoveryDeleteRequest',
};

/// Descriptor for `DiscoveryDeleteRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoveryDeleteRequestDescriptor =
    $convert.base64Decode('ChZEaXNjb3ZlcnlEZWxldGVSZXF1ZXN0');

@$core.Deprecated('Use discoveryDeleteResponseDescriptor instead')
const DiscoveryDeleteResponse$json = {
  '1': 'DiscoveryDeleteResponse',
  '2': [
    {
      '1': 'discovery',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.ddisc.Discovery',
      '10': 'discovery'
    },
  ],
};

/// Descriptor for `DiscoveryDeleteResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoveryDeleteResponseDescriptor =
    $convert.base64Decode(
        'ChdEaXNjb3ZlcnlEZWxldGVSZXNwb25zZRIuCglkaXNjb3ZlcnkYASABKAsyEC5kZGlzYy5EaX'
        'Njb3ZlcnlSCWRpc2NvdmVyeQ==');
