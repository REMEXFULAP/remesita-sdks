/// Distribution split item used in payment authorization and initiate requests.
class DistributionItem {
  final String account;
  final double? fixedAmount;
  final double? percentageAmount;

  const DistributionItem({
    required this.account,
    this.fixedAmount,
    this.percentageAmount,
  });

  Map<String, dynamic> toJson() => <String, dynamic>{
        'account': account,
        if (fixedAmount != null) 'fixed_amount': fixedAmount,
        if (percentageAmount != null) 'percentage_amount': percentageAmount,
      };
}

/// Recurring subscription configuration for payment authorization / capture.
class SubscriptionConfig {
  final int? id;
  final double amount;
  final String frequency; // daily | weekly | monthly | yearly
  final int? times;
  final String start; // ISO-8601 date-time
  final String end; // ISO-8601 date-time

  const SubscriptionConfig({
    this.id,
    required this.amount,
    required this.frequency,
    this.times,
    required this.start,
    required this.end,
  });

  Map<String, dynamic> toJson() => <String, dynamic>{
        if (id != null) 'id': id,
        'amount': amount,
        'frequency': frequency,
        if (times != null) 'times': times,
        'start': start,
        'end': end,
      };
}

/// Response returned from `POST /rest/v1/auth`.
class AuthResult {
  final String accessToken;
  final Map<String, dynamic>? user;
  final Map<String, dynamic> raw;

  const AuthResult({
    required this.accessToken,
    this.user,
    required this.raw,
  });

  factory AuthResult.fromJson(Map<String, dynamic> json) {
    final userRaw = json['user'];
    return AuthResult(
      accessToken: json['accessToken']?.toString() ?? '',
      user: userRaw is Map<String, dynamic> ? userRaw : null,
      raw: json,
    );
  }
}

/// Response returned from `POST /rest/v1/payment/initiate`.
class PaymentInitiateResult {
  final String? status;
  final String? order;
  final String? paymentAuthorizationToken;
  final String? feeAssumedBy;
  final double? fee;
  final double? totalAmount;
  final String? paymentSession;
  final List<dynamic>? options;
  final Map<String, dynamic> raw;

  const PaymentInitiateResult({
    this.status,
    this.order,
    this.paymentAuthorizationToken,
    this.feeAssumedBy,
    this.fee,
    this.totalAmount,
    this.paymentSession,
    this.options,
    required this.raw,
  });

  factory PaymentInitiateResult.fromJson(Map<String, dynamic> json) {
    final normalizedFeeAssumedBy =
        (json['feeAssumedBy'] ?? json['feeAassumedBy'])?.toString();
    final normalizedRaw = Map<String, dynamic>.from(json);
    if (normalizedFeeAssumedBy != null) {
      normalizedRaw['feeAssumedBy'] = normalizedFeeAssumedBy;
    }

    final rawFee = normalizedRaw['fee'];
    final rawTotal = normalizedRaw['totalAmount'];
    final rawOptions = normalizedRaw['options'];

    return PaymentInitiateResult(
      status: normalizedRaw['status']?.toString(),
      order: normalizedRaw['order']?.toString(),
      paymentAuthorizationToken: normalizedRaw['paymentAuthorizationToken']?.toString(),
      feeAssumedBy: normalizedFeeAssumedBy,
      fee: rawFee is num ? rawFee.toDouble() : double.tryParse('${rawFee ?? ''}'),
      totalAmount: rawTotal is num ? rawTotal.toDouble() : double.tryParse('${rawTotal ?? ''}'),
      paymentSession: normalizedRaw['paymentSession']?.toString(),
      options: rawOptions is List<dynamic> ? rawOptions : null,
      raw: normalizedRaw,
    );
  }
}
