import Foundation
import BazicCoreC

public enum BazicCore {
    public static func version() -> Int64 {
        return bazic_core_version()
    }

    public static func scoreRisk(creditScore: Int64, debtRatioPct: Int64) -> Int64 {
        return bazic_score_risk(creditScore, debtRatioPct)
    }

    public static func compoundBalance(principal: Double, rate: Double, periods: Int64) -> Double {
        return bazic_compound_balance(principal, rate, periods)
    }
}
