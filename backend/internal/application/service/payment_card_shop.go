package service

import (
	"context"
	"net/url"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/ent/paymentproviderinstance"
	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/payment"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
)

type CardShopLink struct {
	ProviderID int64  `json:"provider_id"`
	Name       string `json:"name"`
	Scene      string `json:"scene"`
	Method     string `json:"method"`
	URL        string `json:"url"`
}

var cardShopScenes = []string{"recharge", "subscription"}

func validateCardShop(config map[string]string, types string) error {
	if strings.TrimSpace(types) == "" {
		return infraerrors.BadRequest("VALIDATION_ERROR", "select a card shop payment method")
	}
	for _, method := range splitTypes(types) {
		if method != payment.TypeAlipay && method != payment.TypeWxpay {
			return infraerrors.BadRequest("VALIDATION_ERROR", "invalid card shop payment method")
		}
	}
	if config["recharge"] == "" && config["subscription"] == "" {
		return infraerrors.BadRequest("VALIDATION_ERROR", "provide a default card shop URL")
	}
	selectedMethods := make(map[string]struct{}, len(splitTypes(types)))
	for _, method := range splitTypes(types) {
		selectedMethods[method] = struct{}{}
	}
	for _, scene := range cardShopScenes {
		for _, method := range []string{payment.TypeAlipay, payment.TypeWxpay} {
			if _, selected := selectedMethods[method]; !selected {
				continue
			}
			raw := config[scene+"_"+method]
			if raw == "" {
				continue
			}
			u, err := url.Parse(raw)
			if config[scene] == "" || err != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "\\ \t\r\n") {
				return infraerrors.BadRequest("VALIDATION_ERROR", "invalid card shop URL or missing scene default: "+scene+"_"+method)
			}
		}
		if raw := config[scene]; raw != "" {
			u, err := url.Parse(raw)
			if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "\\ \t\r\n") {
				return infraerrors.BadRequest("VALIDATION_ERROR", "invalid card shop URL: "+scene)
			}
		}
	}
	return nil
}

func (s *PaymentConfigService) CardShopLinks(ctx context.Context) ([]CardShopLink, error) {
	shops, err := s.entClient.PaymentProviderInstance.Query().Where(paymentproviderinstance.ProviderKey(payment.TypeCardShop), paymentproviderinstance.Enabled(true)).Order(paymentproviderinstance.BySortOrder(), paymentproviderinstance.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	var links []CardShopLink
	for _, shop := range shops {
		config, err := s.decryptConfig(shop.Config)
		if err != nil {
			continue
		}
		if err := validateCardShop(config, shop.SupportedTypes); err != nil {
			continue
		}
		for _, scene := range cardShopScenes {
			if config[scene] == "" {
				continue
			}
			for _, method := range splitTypes(shop.SupportedTypes) {
				target := config[scene+"_"+method]
				if target == "" {
					target = config[scene]
				}
				links = append(links, CardShopLink{ProviderID: shop.ID, Name: shop.Name, Scene: scene, Method: method, URL: target})
			}
		}
	}
	return links, nil
}
