/// Result of a local merchant fee and gross/net calculation.
class MerchantAmountCalculation {
  /// Amount to pass as the charge amount in payment link / payment initiate calls.
  final double chargeAmount;

  /// Net amount the merchant receives after processing fees.
  final double netAmount;

  /// Total amount paid by the customer.
  final double payerTotal;

  /// Calculated fee amount.
  final double fee;

  /// Fixed fee component in USD/SRM.
  final double fixFee;

  /// Percentage fee component as a decimal fraction (e.g. 0.05 for 5%).
  final double percentFee;

  /// Fee bearer (`"payer"` or `"collector"`).
  final String feeAssumedBy;

  const MerchantAmountCalculation({
    required this.chargeAmount,
    required this.netAmount,
    required this.payerTotal,
    required this.fee,
    required this.fixFee,
    required this.percentFee,
    required this.feeAssumedBy,
  });

  Map<String, dynamic> toJson() => {
        'chargeAmount': chargeAmount,
        'netAmount': netAmount,
        'payerTotal': payerTotal,
        'fee': fee,
        'fixFee': fixFee,
        'percentFee': percentFee,
        'feeAssumedBy': feeAssumedBy,
      };
}

/// Computes the merchant charge amount, fee, and payer total locally using the
/// Remesita gateway fee formula (`fee = fixFee + amount * percentFee`).
///
/// - When [feeAssumedBy] is `"collector"` (default), [desiredNetAmount] is grossed
///   up so the merchant nets [desiredNetAmount] after fees:
///   `chargeAmount = (desiredNetAmount + fixFee) / (1 - percentFee)`.
/// - When [feeAssumedBy] is `"payer"`, the payer pays fees on top of
///   [desiredNetAmount], so `chargeAmount = desiredNetAmount` and
///   `payerTotal = desiredNetAmount + fixFee + desiredNetAmount * percentFee`.
MerchantAmountCalculation calculateMerchantAmount({
  required double desiredNetAmount,
  double fixFee = 0.0,
  double percentFee = 0.0,
  String feeAssumedBy = 'collector',
}) {
  if (!desiredNetAmount.isFinite || desiredNetAmount <= 0) {
    throw ArgumentError.value(desiredNetAmount, 'desiredNetAmount', 'Must be a positive finite number.');
  }
  if (!fixFee.isFinite || fixFee < 0) {
    throw ArgumentError.value(fixFee, 'fixFee', 'Must be a non-negative finite number.');
  }
  if (!percentFee.isFinite || percentFee < 0 || percentFee >= 1) {
    throw ArgumentError.value(percentFee, 'percentFee', 'Must be a decimal fraction in [0, 1).');
  }

  final normalizedBearer = feeAssumedBy.trim().toLowerCase() == 'payer' ? 'payer' : 'collector';

  if (normalizedBearer == 'payer') {
    final fee = _round2(fixFee + (desiredNetAmount * percentFee));
    final net = _round2(desiredNetAmount);
    final total = _round2(net + fee);
    return MerchantAmountCalculation(
      chargeAmount: net,
      netAmount: net,
      payerTotal: total,
      fee: fee,
      fixFee: fixFee,
      percentFee: percentFee,
      feeAssumedBy: normalizedBearer,
    );
  }

  final gross = _round2((desiredNetAmount + fixFee) / (1.0 - percentFee));
  final net = _round2(desiredNetAmount);
  final fee = _round2(gross - net);
  return MerchantAmountCalculation(
    chargeAmount: gross,
    netAmount: net,
    payerTotal: gross,
    fee: fee,
    fixFee: fixFee,
    percentFee: percentFee,
    feeAssumedBy: normalizedBearer,
  );
}

double _round2(double value) => (value * 100.0).roundToDouble() / 100.0;
