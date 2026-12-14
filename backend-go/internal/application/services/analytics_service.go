package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
)

type AnalyticsService struct {
	userRepo         ports.UserRepository
	propertyRepo     ports.PropertyRepository
	propertyViewRepo ports.PropertyViewRepository
	inquiryRepo      ports.InquiryRepository
	contactEventRepo ports.ContactEventRepository
	auditLogRepo     ports.AuditLogRepository
}

func NewAnalyticsService(
	userRepo ports.UserRepository,
	propertyRepo ports.PropertyRepository,
	propertyViewRepo ports.PropertyViewRepository,
	inquiryRepo ports.InquiryRepository,
	contactEventRepo ports.ContactEventRepository,
	auditLogRepo ports.AuditLogRepository,
) *AnalyticsService {
	return &AnalyticsService{
		userRepo:         userRepo,
		propertyRepo:     propertyRepo,
		propertyViewRepo: propertyViewRepo,
		inquiryRepo:      inquiryRepo,
		contactEventRepo: contactEventRepo,
		auditLogRepo:     auditLogRepo,
	}
}

func (s *AnalyticsService) GetOverviewAnalytics(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error) {
	totalUsers, err := s.userRepo.CountAll(ctx)
	if err != nil {
		totalUsers = 0
		log.Error().Err(err).Msg("Failed to count total users")
	}

	totalDelalas, err := s.userRepo.CountByRole(ctx, enums.UserRoleDelala)
	if err != nil {
		totalDelalas = 0
		log.Error().Err(err).Msg("Failed to count delalas")
	}

	totalProperties, err := s.propertyRepo.Count(ctx, dtos.PropertyFilters{Status: stringPtr("ALL")})
	if err != nil {
		totalProperties = 0
		log.Error().Err(err).Msg("Failed to count properties")
	}

	availableProperties, err := s.propertyRepo.Count(ctx, dtos.PropertyFilters{Status: stringPtr("AVAILABLE")})
	if err != nil {
		availableProperties = 0
		log.Error().Err(err).Msg("Failed to count available properties")
	}

	soldProperties, err := s.propertyRepo.Count(ctx, dtos.PropertyFilters{Status: stringPtr("SOLD")})
	if err != nil {
		soldProperties = 0
		log.Error().Err(err).Msg("Failed to count sold properties")
	}

	totalViews, err := s.propertyViewRepo.CountAll(ctx)
	if err != nil {
		totalViews = 0
		log.Error().Err(err).Msg("Failed to count total views")
	}

	totalInquiries, err := s.inquiryRepo.CountAll(ctx)
	if err != nil {
		totalInquiries = 0
		log.Error().Err(err).Msg("Failed to count total inquiries")
	}

	phoneReveals, err := s.contactEventRepo.CountAllByType(ctx, enums.ContactTypePhoneReveal)
	if err != nil {
		phoneReveals = 0
		log.Error().Err(err).Msg("Failed to count phone reveals")
	}

	whatsappClicks, err := s.contactEventRepo.CountAllByType(ctx, enums.ContactTypeWhatsAppClick)
	if err != nil {
		whatsappClicks = 0
		log.Error().Err(err).Msg("Failed to count whatsapp clicks")
	}

	registrationsByDay, _ := s.auditLogRepo.GetRegistrationsByDay(ctx, 30)
	viewsByDay, _ := s.propertyViewRepo.ViewsByDay(ctx, 30)
	inquiriesByDay, _ := s.inquiryRepo.GetByDay(ctx, 30)
	popularityByLocation, _ := s.propertyRepo.GetPopularityByLocation(ctx)
	topProperties, _ := s.propertyViewRepo.TopProperties(ctx, 10)
	recentUsers, _ := s.userRepo.GetRecent(ctx, 10)

	registrationsByDay = nonNilPairs(registrationsByDay)
	viewsByDay = nonNilPairs(viewsByDay)
	inquiriesByDay = nonNilPairs(inquiriesByDay)
	popularityByLocation = nonNilPairs(popularityByLocation)
	if topProperties == nil {
		topProperties = []dtos.TripleStringInt64{}
	}
	if recentUsers == nil {
		recentUsers = []dtos.TripleString{}
	}

	return &dtos.OverviewAnalyticsDTO{
		TotalUsers:           totalUsers,
		TotalDelalas:         totalDelalas,
		TotalProperties:      totalProperties,
		AvailableProperties:  availableProperties,
		SoldProperties:       soldProperties,
		TotalViews:           totalViews,
		TotalInquiries:       totalInquiries,
		PhoneReveals:         phoneReveals,
		WhatsAppClicks:       whatsappClicks,
		RegistrationsByDay:   registrationsByDay,
		ViewsByDay:           viewsByDay,
		InquiriesByDay:       inquiriesByDay,
		PopularityByLocation: popularityByLocation,
		TopProperties:        topProperties,
		RecentUsers:          recentUsers,
	}, nil
}

func (s *AnalyticsService) GetDelalaAnalytics(ctx context.Context, delalaID uuid.UUID) (*dtos.DelalaAnalyticsDTO, error) {
	// Verify delala exists
	user, err := s.userRepo.FindByID(ctx, delalaID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find delala", err)
	}
	if user == nil {
		return nil, errors.NewNotFoundError("delala not found")
	}

	totalProperties, err := s.propertyRepo.CountByBrokerID(ctx, delalaID, dtos.PropertyFilters{Status: stringPtr("ALL")})
	if err != nil {
		totalProperties = 0
		log.Error().Err(err).Msg("Failed to count delala properties")
	}

	availableProperties, err := s.propertyRepo.CountByBrokerID(ctx, delalaID, dtos.PropertyFilters{Status: stringPtr("AVAILABLE")})
	if err != nil {
		availableProperties = 0
		log.Error().Err(err).Msg("Failed to count available properties")
	}

	soldProperties, err := s.propertyRepo.CountByBrokerID(ctx, delalaID, dtos.PropertyFilters{Status: stringPtr("SOLD")})
	if err != nil {
		soldProperties = 0
		log.Error().Err(err).Msg("Failed to count sold properties")
	}

	totalViews, err := s.propertyViewRepo.CountByBrokerID(ctx, delalaID)
	if err != nil {
		totalViews = 0
		log.Error().Err(err).Msg("Failed to count delala views")
	}

	totalInquiries, err := s.inquiryRepo.CountByBrokerID(ctx, delalaID)
	if err != nil {
		totalInquiries = 0
		log.Error().Err(err).Msg("Failed to count delala inquiries")
	}

	phoneReveals, err := s.contactEventRepo.CountByBrokerID(ctx, delalaID, enums.ContactTypePhoneReveal)
	if err != nil {
		phoneReveals = 0
		log.Error().Err(err).Msg("Failed to count phone reveals")
	}

	whatsappClicks, err := s.contactEventRepo.CountByBrokerID(ctx, delalaID, enums.ContactTypeWhatsAppClick)
	if err != nil {
		whatsappClicks = 0
		log.Error().Err(err).Msg("Failed to count whatsapp clicks")
	}

	viewsByDay, _ := s.propertyViewRepo.ViewsByDayForBroker(ctx, delalaID, 30)
	inquiriesByDay, _ := s.inquiryRepo.GetByBrokerByDay(ctx, delalaID, 30)
	topProperties, _ := s.propertyViewRepo.TopPropertiesByBroker(ctx, delalaID, 10)

	viewsByDay = nonNilPairs(viewsByDay)
	inquiriesByDay = nonNilPairs(inquiriesByDay)
	if topProperties == nil {
		topProperties = []dtos.TripleStringInt64{}
	}

	return &dtos.DelalaAnalyticsDTO{
		TotalProperties:     totalProperties,
		AvailableProperties: availableProperties,
		SoldProperties:      soldProperties,
		TotalViews:          totalViews,
		TotalInquiries:      totalInquiries,
		PhoneReveals:        phoneReveals,
		WhatsAppClicks:      whatsappClicks,
		ViewsByDay:          viewsByDay,
		InquiriesByDay:      inquiriesByDay,
		TopProperties:       topProperties,
	}, nil
}

func (s *AnalyticsService) GetPropertyAnalytics(ctx context.Context, delalaID uuid.UUID) ([]*dtos.PropertyAnalyticsDTO, error) {
	properties, err := s.propertyRepo.FindByBrokerID(ctx, delalaID, dtos.PropertyFilters{Status: stringPtr("ALL")}, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find delala properties", err)
	}

	analytics := []*dtos.PropertyAnalyticsDTO{}
	for _, prop := range properties {
		views, _ := s.propertyViewRepo.CountByPropertyID(ctx, prop.ID)
		inquiries, _ := s.inquiryRepo.CountByPropertyID(ctx, prop.ID)
		phoneReveals, _ := s.contactEventRepo.CountByType(ctx, enums.ContactTypePhoneReveal, &prop.ID)
		whatsappClicks, _ := s.contactEventRepo.CountByType(ctx, enums.ContactTypeWhatsAppClick, &prop.ID)

		analytics = append(analytics, &dtos.PropertyAnalyticsDTO{
			PropertyID:     prop.ID.String(),
			Title:          prop.Title,
			Views:          views,
			Inquiries:      inquiries,
			PhoneReveals:   phoneReveals,
			WhatsAppClicks: whatsappClicks,
		})
	}

	return analytics, nil
}

func (s *AnalyticsService) GetTopProperties(ctx context.Context, limit int) ([]dtos.TripleStringInt64, error) {
	top, err := s.propertyViewRepo.TopProperties(ctx, limit)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to get top properties", err)
	}
	if top == nil {
		top = []dtos.TripleStringInt64{}
	}
	return top, nil
}

func nonNilPairs(pairs []dtos.PairStringInt64) []dtos.PairStringInt64 {
	if pairs == nil {
		return []dtos.PairStringInt64{}
	}
	return pairs
}

func stringPtr(s string) *string {
	return &s
}

var _ ports.AnalyticsService = (*AnalyticsService)(nil)
