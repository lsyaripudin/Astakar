package usecases

import (
    consumerUseCase "asta-karya-application/usecases/consumers"
    familyCardUseCase "asta-karya-application/usecases/familycard"
    limitUseCase "asta-karya-application/usecases/limits"
    transactionUseCase "asta-karya-application/usecases/siswa"
    visaUseCase "asta-karya-application/usecases/visa"
    userUseCase "asta-karya-application/usecases/users"
)

type UseCases struct {
    UserUseCase     userUseCase.UserUseCase
    SiswaUseCase    transactionUseCase.SiswaUseCase
    ConsumerUseCase consumerUseCase.ConsumerUseCase
    LimitUseCase    limitUseCase.LimiUseCase
    FamilyCardUseCase familyCardUseCase.FamilyCardUseCase
    VisaApplicationUseCase visaUseCase.VisaApplicationUseCase
}

func NewUseCases(userUC userUseCase.UserUseCase, siswaUC transactionUseCase.SiswaUseCase, consumerUC consumerUseCase.ConsumerUseCase, limitUC limitUseCase.LimiUseCase, familyUC familyCardUseCase.FamilyCardUseCase, visaUC visaUseCase.VisaApplicationUseCase) *UseCases {
    return &UseCases{
        UserUseCase:     userUC,
        SiswaUseCase:    siswaUC,
        ConsumerUseCase: consumerUC,
        LimitUseCase:    limitUC,
        FamilyCardUseCase: familyUC,
        VisaApplicationUseCase: visaUC,
    }
}
